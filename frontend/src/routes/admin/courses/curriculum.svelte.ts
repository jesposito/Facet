import { toggleSelection } from '$lib/admin/selection';
import { get } from 'svelte/store';
import { t } from 'svelte-i18n';
import type ReorderAnnouncer from '$lib/components/admin/ReorderAnnouncer.svelte';
import type { ListLoader } from '$lib/admin/list-load';
import { toasts, confirm } from '$lib/stores';
import { pb } from '$lib/pocketbase';
import { readAllRecords } from '$lib/admin/read-all-records';
import {
	DraftReadError,
	findDraftRecord,
	mayHaveLanded,
	newRecordId
} from '$lib/admin/create-record';
import type { Course, Lesson, Module, QuizQuestion } from './types';
import { WRITE_TIMEOUT_MS, UPLOAD_TIMEOUT_MS, isRecord } from './course-data';
type LoadedQuestion = Omit<QuizQuestion, 'options'> & { options: QuizQuestion['options'] | null };
type LoadedQuiz = {
	id: string;
	title: string;
	passing_score: number;
	max_attempts: number;
	randomize_questions: boolean;
	questions: LoadedQuestion[];
};

// The GET's other 404s mean a wrong course or lesson, so only this one reads as "no quiz yet".
const NO_QUIZ_ERROR = 'no quiz found for this lesson';

function isQuizOption(value: unknown) {
	return isRecord(value) && typeof value.text === 'string' && typeof value.is_correct === 'boolean';
}

function isLoadedQuestion(value: unknown) {
	return (
		isRecord(value) &&
		typeof value.id === 'string' &&
		typeof value.question_text === 'string' &&
		(value.question_type === 'multiple_choice' || value.question_type === 'true_false') &&
		// The stored options field is optional, and an empty one comes back as null.
		(value.options === null ||
			(Array.isArray(value.options) && value.options.every(isQuizOption))) &&
		typeof value.explanation === 'string' &&
		typeof value.points === 'number' &&
		typeof value.sort_order === 'number'
	);
}

function isLoadedQuiz(value: unknown, lessonId: string): value is LoadedQuiz {
	return (
		isRecord(value) &&
		typeof value.id === 'string' &&
		value.id !== '' &&
		value.lesson === lessonId &&
		typeof value.title === 'string' &&
		typeof value.passing_score === 'number' &&
		typeof value.max_attempts === 'number' &&
		typeof value.randomize_questions === 'boolean' &&
		Array.isArray(value.questions) &&
		value.questions.every(isLoadedQuestion)
	);
}

// Keep the editor alive across tab changes and pending requests. The course and
// curriculum share one write guard, including when a draft is closed mid-save.
export function createCurriculum(
	listLoad: ListLoader,
	loadCourses: () => Promise<boolean>,
	course: { readonly current: Course | null; saving: boolean }
) {
	class CurriculumForm {
		// Shared screen-reader announcer for keyboard curriculum reorder (modules + lessons).
		reorderAnnouncer = $state<ReorderAnnouncer | undefined>(undefined);

		// Curriculum state
		courseModules: Module[] = $state([]);
		courseLessons: Record<string, Lesson[]> = $state({});
		expandedModules: Set<string> = $state(new Set());
		expandedLessons: Set<string> = $state(new Set());
		loadingCurriculum = $state(false);
		// Set when a read confirms this course's rows. Writes wait for a confirmed, current read.
		curriculumCourseId: string | null = $state(null);
		curriculumFailed = $state(false);
		curriculumReady = $derived.by(
			() =>
				!!course.current &&
				this.curriculumCourseId === course.current.id &&
				!this.curriculumFailed &&
				!this.loadingCurriculum
		);

		// Inline module form
		showModuleForm = $state(false);
		editingModule: Module | null = $state(null);
		moduleTitle = $state('');
		moduleDescription = $state('');
		moduleDripDaysAfterEnrollment = $state('');
		moduleDripUnlockDate = $state('');
		moduleFormRun = 0;
		moduleFormLocked = $state(false);
		moduleSavingId: string | null = $state(null);
		moduleDraftId = newRecordId();
		moduleCreateSent = false;
		moduleCreateIssue: '' | 'unknown' | 'differs' = $state('');

		// Inline lesson form
		showLessonForm: string | null = $state(null);
		editingLesson: { lesson: Lesson; moduleId: string } | null = $state(null);
		lessonTitle = $state('');
		lessonContentType: 'video' | 'text' | 'mixed' | 'quiz' = $state('mixed');
		lessonVideoUrl = $state('');
		lessonContent = $state('');
		lessonEstimatedMinutes = $state(0);
		lessonIsPreview = $state(false);
		lessonAttachmentFiles: FileList | null = $state(null);
		lessonFileInput = $state<HTMLInputElement | undefined>(undefined);
		lessonPreviewMode = $state(false);
		// Set while this form's Save is in flight, so nothing changes under it. Leaving clears it.
		lessonFormLocked = $state(false);
		// The lesson a Save is writing, until its reloads finish. Leaving the form doesn't clear this,
		// so the lesson can't reopen on old fields. One page write runs at a time, so one ID covers it.
		lessonSavingId: string | null = $state(null);

		// Quiz builder state
		quizTitle = $state('');
		quizPassingScore = $state(70);
		quizMaxAttempts = $state(0);
		quizRandomize = $state(false);
		quizQuestions: QuizQuestion[] = $state([]);
		quizId: string | null = $state(null);
		loadingQuiz = $state(false);
		// The lesson a read confirmed. A new lesson can't have a quiz yet, so it needs no read.
		quizLessonId: string | null = $state(null);
		quizFailed = $state(false);
		// Set when a save starts. Reads then confirm what's stored without replacing the draft.
		quizDraftHeld = $state(false);
		quizLanded = false;
		quizSaveIssue: '' | 'partial' | 'conflict' = $state('');
		// Moves on whenever the lesson form opens or closes, so a slow save can tell it was left.
		lessonFormRun = 0;
		// Names the record this form will create, so a lost response can be looked up, not repeated.
		lessonDraftId = newRecordId();
		// The files the last create carried. Once set, a new save looks the record up before creating.
		lessonCreateSent: File[] | null = null;
		lessonCreateIssue: '' | 'unknown' | 'differs' = $state('');
		quizReady = $derived.by(
			() =>
				!this.quizFailed &&
				!this.loadingQuiz &&
				(!this.editingLesson || this.quizLessonId === this.editingLesson.lesson.id)
		);
		quizEditable = $derived(this.quizReady || this.quizDraftHeld);
	}
	const form = new CurriculumForm();
	function loadCurriculum(courseId: string) {
		form.loadingCurriculum = true;
		return listLoad.read(
			'curriculum',
			(_requestKey, signal) =>
				Promise.all([
					readAllRecords<Module>(
						'modules',
						{ filter: `course="${courseId}"`, sort: 'sort_order', perPage: '500' },
						signal
					),
					readAllRecords<Lesson>(
						'lessons',
						{
							filter: `module.course="${courseId}"`,
							sort: 'module.sort_order,sort_order',
							perPage: '500'
						},
						signal
					)
				]),
			([modulesResult, lessonsResult]) => {
				form.courseModules = modulesResult;

				const lessonsByModule: Record<string, Lesson[]> = {};
				for (const module of form.courseModules) {
					lessonsByModule[module.id] = [];
				}
				for (const lesson of lessonsResult) {
					if (lessonsByModule[lesson.module]) {
						lessonsByModule[lesson.module].push(lesson);
					}
				}

				form.courseLessons = lessonsByModule;
				form.expandedModules = new Set(form.courseModules.map((m) => m.id));
				form.curriculumCourseId = courseId;
				form.curriculumFailed = false;
				form.loadingCurriculum = false;
			},
			(err) => {
				console.error('Failed to load curriculum:', err);
				toasts.add('error', get(t)('admin.courses.error_load_curriculum'));
				form.curriculumFailed = true;
				form.loadingCurriculum = false;
			}
		);
	}

	// Drops the last course's rows, open drafts and any read still in flight.
	function clearCurriculum() {
		listLoad.cancelRead('curriculum');
		form.curriculumCourseId = null;
		form.curriculumFailed = false;
		form.loadingCurriculum = false;
		form.courseModules = [];
		form.courseLessons = {};
		form.expandedModules = new Set();
		form.expandedLessons = new Set();
		closeModuleForm();
		closeLessonForm();
	}

	async function retryCurriculum() {
		if (!course.current) return;
		const opener = document.activeElement;
		await loadCurriculum(course.current.id);
		await listLoad.restoreFocus(opener);
	}

	// Curriculum writes share the page's write guard and also need a confirmed read of this course.
	function curriculumWrite<A extends unknown[]>(run: (...args: A) => Promise<void>) {
		return listLoad.exclusive(async (...args: A) => {
			if (form.curriculumReady) await run(...args);
			else toasts.add('error', get(t)('admin.courses.curriculum_failed'));
		});
	}

	function toggleModuleExpand(moduleId: string) {
		form.expandedModules = toggleSelection(form.expandedModules, moduleId);
	}
	function toggleLessonExpand(lessonId: string) {
		form.expandedLessons = toggleSelection(form.expandedLessons, lessonId);
	}

	// Module management
	function openNewModuleForm() {
		form.moduleFormRun += 1;
		form.moduleFormLocked = false;
		form.moduleDraftId = newRecordId();
		form.moduleCreateSent = false;
		form.moduleCreateIssue = '';
		form.editingModule = null;
		form.moduleTitle = '';
		form.moduleDescription = '';
		form.moduleDripDaysAfterEnrollment = '';
		form.moduleDripUnlockDate = '';
		form.showModuleForm = true;
	}

	function openEditModuleForm(module: Module) {
		if (module.id === form.moduleSavingId) return;
		form.moduleFormRun += 1;
		form.moduleFormLocked = false;
		form.moduleCreateIssue = '';
		form.editingModule = module;
		form.moduleTitle = module.title;
		form.moduleDescription = module.description || '';
		form.moduleDripDaysAfterEnrollment = module.drip_days_after_enrollment
			? String(module.drip_days_after_enrollment)
			: '';
		form.moduleDripUnlockDate = module.drip_unlock_date || '';
		form.showModuleForm = true;
	}

	function closeModuleForm() {
		form.moduleFormRun += 1;
		form.moduleFormLocked = false;
		form.moduleDraftId = newRecordId();
		form.moduleCreateSent = false;
		form.moduleCreateIssue = '';
		form.showModuleForm = false;
		form.editingModule = null;
		form.moduleTitle = '';
		form.moduleDescription = '';
		form.moduleDripDaysAfterEnrollment = '';
		form.moduleDripUnlockDate = '';
	}

	function moduleWriteOptions() {
		return { requestKey: null, signal: AbortSignal.timeout(WRITE_TIMEOUT_MS) };
	}

	type ModuleDraft = {
		id?: string;
		title: string;
		description: string;
		sort_order: number;
		course: string;
		drip_days_after_enrollment: number;
		drip_unlock_date: string;
	};

	async function createDraftModule(
		data: ModuleDraft,
		isCurrent: () => boolean
	): Promise<{ module: Module; readBack: boolean } | null> {
		const id = form.moduleDraftId;
		const records = pb.collection('modules');
		data.id = id;
		if (form.moduleCreateSent) {
			const module = await findDraftRecord<Module>(records, id);
			if (module) return { module, readBack: true };
			if (!isCurrent()) return null;
		}

		form.moduleCreateSent = true;
		try {
			const module = await records.create<Module>(data, moduleWriteOptions());
			return { module, readBack: false };
		} catch (err) {
			if (!mayHaveLanded(err)) {
				if (isCurrent()) form.moduleCreateSent = false;
				throw err;
			}
			const module = await findDraftRecord<Module>(records, id);
			if (!module) throw err;
			return { module, readBack: true };
		}
	}

	function moduleMatches(stored: Module, intent: ModuleDraft) {
		return (
			stored.title === intent.title &&
			(stored.description || '') === intent.description &&
			stored.course === intent.course &&
			(stored.drip_days_after_enrollment || 0) === intent.drip_days_after_enrollment &&
			(stored.drip_unlock_date || '') === intent.drip_unlock_date
		);
	}

	const saveModule = curriculumWrite(async () => {
		if (!form.moduleTitle.trim() || !course.current) return;

		const courseId = course.current.id;
		const existingModule = form.editingModule;
		const formRun = form.moduleFormRun;
		const isCurrent = () => formRun === form.moduleFormRun;
		const data: ModuleDraft = {
			title: form.moduleTitle.trim(),
			description: form.moduleDescription.trim(),
			sort_order: existingModule ? existingModule.sort_order : form.courseModules.length + 1,
			course: courseId,
			drip_days_after_enrollment: form.moduleDripDaysAfterEnrollment
				? parseInt(form.moduleDripDaysAfterEnrollment)
				: 0,
			drip_unlock_date: form.moduleDripUnlockDate
				? new Date(form.moduleDripUnlockDate).toISOString()
				: ''
		};
		let issue: typeof form.moduleCreateIssue = '';
		course.saving = true;
		form.moduleFormLocked = true;
		form.moduleSavingId = existingModule?.id ?? form.moduleDraftId;
		try {
			let savedModule = existingModule;
			if (existingModule) {
				await pb.collection('modules').update(existingModule.id, data, moduleWriteOptions());
			} else {
				const created = await createDraftModule(data, isCurrent);
				if (!created) return;
				savedModule = created.module;
				if (isCurrent()) {
					form.editingModule = created.module;
					if (created.readBack && !moduleMatches(created.module, data)) issue = 'differs';
				}
			}

			toasts.add(
				'success',
				get(t)(existingModule ? 'admin.courses.module_updated' : 'admin.courses.module_created')
			);
			if (course.current?.id === courseId) await loadCurriculum(courseId);
			if (
				isCurrent() &&
				!issue &&
				form.curriculumCourseId === courseId &&
				!form.curriculumFailed &&
				savedModule
			) {
				closeModuleForm();
			}
			await loadCourses();
		} catch (err) {
			console.error('Failed to save module:', err);
			if (err instanceof DraftReadError && isCurrent()) issue = 'unknown';
			else toasts.add('error', get(t)('admin.courses.error_save_module'));
		} finally {
			if (isCurrent()) form.moduleCreateIssue = issue;
			course.saving = false;
			form.moduleFormLocked = false;
			form.moduleSavingId = null;
		}
	});

	// Deletes through the route that removes a module or lesson and its records in one transaction.
	// A refusal changes nothing, so the list and any open draft stay. Only a delete that succeeded,
	// or an answer that leaves the outcome open, reads the list again.
	async function deleteCurriculumItem(
		courseId: string,
		path: string,
		messages: { deleted: string; failed: string; refused: string },
		onDeleted: () => void
	) {
		// Stays 0 when no reply can be trusted, and then the delete may still have landed.
		let status = 0;
		try {
			const response = await fetch(`/api/admin/courses/${courseId}/${path}`, {
				method: 'DELETE',
				headers: pb.authStore.isValid ? { Authorization: `Bearer ${pb.authStore.token}` } : {},
				signal: AbortSignal.timeout(WRITE_TIMEOUT_MS)
			});
			const data: unknown = await response.json();
			if (!response.ok || (isRecord(data) && data.status === 'deleted')) status = response.status;
		} catch (err) {
			console.error('Failed to delete curriculum item:', err);
		}

		const deleted = status === 200;
		if (deleted) {
			toasts.add('success', get(t)(messages.deleted));
			onDeleted();
		} else {
			toasts.add('error', get(t)(status === 409 ? messages.refused : messages.failed));
		}
		if (!deleted && status !== 0 && status !== 404) return;
		if (course.current?.id === courseId) await loadCurriculum(courseId);
		await loadCourses();
	}

	const deleteModule = curriculumWrite(async (module: Module) => {
		if (!course.current) return;
		// The dialog and the delete both wait, and the open course can change during either.
		const courseId = course.current.id;
		const path = `modules/${module.id}`;

		const confirmed = await confirm({
			title: get(t)('admin.courses.delete_module'),
			message: get(t)('admin.courses.delete_module_confirm'),
			confirmText: get(t)('admin.courses.confirm_delete'),
			danger: true
		});
		if (!confirmed) return;

		await deleteCurriculumItem(
			courseId,
			path,
			{
				deleted: 'admin.courses.module_deleted',
				failed: 'admin.courses.error_delete_module',
				refused: 'admin.courses.error_delete_module_attempts'
			},
			() => {
				if (form.editingModule?.id === module.id) closeModuleForm();
				if (form.showLessonForm === module.id) closeLessonForm();
			}
		);
	});

	function moveRow<T>(rows: T[], from: number, to: number) {
		const next = [...rows];
		next.splice(to, 0, ...next.splice(from, 1));
		return next;
	}

	// Renumbers the whole list from what's on screen, so moving again also clears tied positions.
	// Rows already in place aren't rewritten, and the reload decides what actually saved.
	async function saveCurriculumOrder(
		collection: 'modules' | 'lessons',
		ordered: { id: string; sort_order: number }[],
		courseId: string,
		stored: () => { id: string; sort_order: number }[]
	) {
		const pending = ordered
			.map((row, index) => ({ id: row.id, sort_order: index + 1, previous: row.sort_order }))
			.filter((row) => row.sort_order !== row.previous);
		const results = await Promise.allSettled(
			pending.map(({ id, sort_order }) =>
				pb
					.collection(collection)
					.update(id, { sort_order }, { signal: AbortSignal.timeout(WRITE_TIMEOUT_MS) })
			)
		);
		const reloaded = await loadCurriculum(courseId);
		const saved = reloaded
			? pending.filter((row) =>
					stored().some(({ id, sort_order }) => id === row.id && sort_order === row.sort_order)
				).length
			: results.filter((result) => result.status === 'fulfilled').length;
		if (saved === pending.length) return true;
		toasts.add(
			'error',
			get(t)(
				reloaded
					? 'admin.courses.curriculum_order_partial'
					: 'admin.courses.curriculum_order_unconfirmed',
				{ values: { saved, total: pending.length } }
			)
		);
		return false;
	}

	const moveModule = curriculumWrite(async (module: Module, direction: 'up' | 'down') => {
		if (!course.current) return;

		const currentIndex = form.courseModules.findIndex((m) => m.id === module.id);
		if (currentIndex === -1) return;
		if (direction === 'up' && currentIndex === 0) return;
		if (direction === 'down' && currentIndex === form.courseModules.length - 1) return;

		const targetIndex = direction === 'up' ? currentIndex - 1 : currentIndex + 1;
		const saved = await saveCurriculumOrder(
			'modules',
			moveRow(form.courseModules, currentIndex, targetIndex),
			course.current.id,
			() => form.courseModules
		);
		if (!saved) return;
		// Announce the new position (1-based) for screen-reader users.
		form.reorderAnnouncer?.announce(
			get(t)('admin.courses.module_moved_announce', {
				values: { title: module.title, position: targetIndex + 1, total: form.courseModules.length }
			})
		);
	});

	// Lesson management
	function openNewLessonForm(moduleId: string) {
		form.editingLesson = null;
		form.lessonTitle = '';
		form.lessonContentType = 'mixed';
		form.lessonVideoUrl = '';
		form.lessonContent = '';
		form.lessonEstimatedMinutes = 0;
		form.lessonIsPreview = false;
		form.showLessonForm = moduleId;
		resetQuizState();
	}

	function openEditLessonForm(lesson: Lesson, moduleId: string) {
		if (!form.curriculumReady || lesson.id === form.lessonSavingId) return;
		form.editingLesson = { lesson, moduleId };
		form.lessonTitle = lesson.title;
		form.lessonContentType = lesson.content_type;
		form.lessonVideoUrl = lesson.video_url || '';
		form.lessonContent = lesson.content || '';
		form.lessonEstimatedMinutes = lesson.estimated_minutes;
		form.lessonIsPreview = lesson.is_preview;
		form.showLessonForm = moduleId;
		form.expandedLessons = new Set(form.expandedLessons).add(lesson.id);
		resetQuizState();
	}

	function closeLessonForm() {
		form.showLessonForm = null;
		form.editingLesson = null;
		form.lessonTitle = '';
		form.lessonContentType = 'mixed';
		form.lessonVideoUrl = '';
		form.lessonContent = '';
		form.lessonEstimatedMinutes = 0;
		form.lessonIsPreview = false;
		form.lessonPreviewMode = false;
		resetQuizState();
	}

	// Clears the input too, so it can't show files that a later Save won't send.
	function clearLessonFiles() {
		form.lessonAttachmentFiles = null;
		if (form.lessonFileInput) form.lessonFileInput.value = '';
	}

	function resetQuizState() {
		listLoad.cancelRead('quiz');
		form.lessonFormRun += 1;
		form.lessonFormLocked = false;
		form.lessonDraftId = newRecordId();
		form.lessonCreateSent = null;
		clearLessonFiles();
		form.lessonCreateIssue = '';
		form.quizTitle = '';
		form.quizPassingScore = 70;
		form.quizMaxAttempts = 0;
		form.quizRandomize = false;
		form.quizQuestions = [];
		form.quizId = null;
		form.loadingQuiz = false;
		form.quizLessonId = null;
		form.quizFailed = false;
		form.quizDraftHeld = false;
		form.quizSaveIssue = '';
	}

	// Reads a lesson's quiz when it's needed, whether it opened as a quiz or was just switched to one.
	$effect(() => {
		if (
			form.lessonContentType === 'quiz' &&
			course.current &&
			form.editingLesson &&
			form.quizLessonId !== form.editingLesson.lesson.id &&
			!form.loadingQuiz &&
			!form.quizFailed &&
			!form.quizDraftHeld
		) {
			loadQuizData(course.current.id, form.editingLesson.lesson.id);
		}
	});

	async function fetchQuiz(courseId: string, lessonId: string, signal: AbortSignal) {
		const response = await fetch(`/api/admin/courses/${courseId}/lessons/${lessonId}/quiz`, {
			headers: pb.authStore.isValid ? { Authorization: `Bearer ${pb.authStore.token}` } : {},
			signal
		});
		const data: unknown = await response.json();
		if (response.status === 404 && isRecord(data) && data.error === NO_QUIZ_ERROR) return null;
		if (!response.ok || !isLoadedQuiz(data, lessonId)) {
			throw new Error(`Quiz read failed (${response.status})`);
		}
		return data;
	}

	function applyQuiz(quiz: LoadedQuiz) {
		form.quizId = quiz.id;
		form.quizTitle = quiz.title;
		form.quizPassingScore = quiz.passing_score;
		form.quizMaxAttempts = quiz.max_attempts;
		form.quizRandomize = quiz.randomize_questions;
		form.quizQuestions = quiz.questions.map((question) => ({
			...question,
			options: question.options ?? [
				{ text: '', is_correct: true },
				{ text: '', is_correct: false }
			]
		}));
	}

	// A deep copy of the quiz on screen. Nothing typed later can reach a request built from it.
	function quizDraft() {
		return {
			title: form.quizTitle || form.lessonTitle,
			passing_score: form.quizPassingScore,
			max_attempts: form.quizMaxAttempts,
			randomize_questions: form.quizRandomize,
			// Starts at 1: the stored field is required, and PocketBase counts 0 as blank.
			questions: $state.snapshot(form.quizQuestions).map((q, i) => ({ ...q, sort_order: i + 1 }))
		};
	}
	type QuizDraft = ReturnType<typeof quizDraft>;

	// After a save, learns what's stored and leaves the draft on screen alone.
	function confirmStoredQuiz(quiz: LoadedQuiz | null, expected: QuizDraft) {
		form.quizId = quiz?.id ?? null;
		form.quizLanded =
			!!quiz &&
			quiz.title === expected.title &&
			quiz.passing_score === expected.passing_score &&
			quiz.max_attempts === expected.max_attempts &&
			quiz.randomize_questions === expected.randomize_questions &&
			quiz.questions.length === expected.questions.length &&
			quiz.questions.every((question, index) => {
				const draft = expected.questions[index];
				return (
					question.question_text === draft.question_text &&
					question.question_type === draft.question_type &&
					question.explanation === draft.explanation &&
					question.points === draft.points &&
					question.sort_order === index + 1 &&
					question.options !== null &&
					question.options.length === draft.options.length &&
					question.options.every(
						(option, optionIndex) =>
							option.text === draft.options[optionIndex].text &&
							option.is_correct === draft.options[optionIndex].is_correct
					)
				);
			});
		form.quizSaveIssue = quiz && !form.quizLanded ? 'conflict' : 'partial';
	}

	function loadQuizData(courseId: string, lessonId: string, expected?: QuizDraft) {
		form.loadingQuiz = true;
		form.quizFailed = false;
		return listLoad.read(
			'quiz',
			(_requestKey, signal) => fetchQuiz(courseId, lessonId, signal),
			(quiz) => {
				form.quizLessonId = lessonId;
				form.loadingQuiz = false;
				if (form.quizDraftHeld) confirmStoredQuiz(quiz, expected ?? quizDraft());
				else if (quiz) applyQuiz(quiz);
			},
			(err) => {
				console.error('Failed to load quiz data:', err);
				form.quizFailed = true;
				form.loadingQuiz = false;
			}
		);
	}

	async function retryQuiz() {
		if (!course.current || !form.editingLesson) return;
		const opener = document.activeElement;
		await loadQuizData(course.current.id, form.editingLesson.lesson.id);
		await listLoad.restoreFocus(opener);
	}

	// True only once the server confirms this quiz is stored.
	// Takes what the Save press captured, so the form changing can't change what's written.
	async function saveQuizData(
		courseId: string,
		lessonId: string,
		quizPayload: QuizDraft,
		savedQuizId: string | null,
		isCurrent: () => boolean
	) {
		const creating = !savedQuizId;
		let status: number;
		try {
			const response = await fetch(`/api/admin/courses/${courseId}/lessons/${lessonId}/quiz`, {
				method: creating ? 'POST' : 'PATCH',
				headers: {
					'Content-Type': 'application/json',
					...(pb.authStore.isValid ? { Authorization: `Bearer ${pb.authStore.token}` } : {})
				},
				body: JSON.stringify(quizPayload),
				signal: AbortSignal.timeout(WRITE_TIMEOUT_MS)
			});
			status = response.status;
			if (response.ok) {
				const data = await response.json();
				if (typeof data?.id !== 'string') throw new Error('Invalid quiz save response');
				if (isCurrent()) form.quizId = data.id;
				return true;
			}
		} catch (err) {
			console.error('Failed to save quiz data:', err);
			status = 0;
		}

		// A PATCH replaces the whole quiz, so pressing Save again is safe. A POST that may have
		// landed, or a 409, must be read back first so a retry can't start a duplicate.
		const unknown = status === 0 || status === 408 || status === 409 || status >= 500;
		if (!creating || !unknown || !isCurrent()) return false;
		form.quizLanded = false;
		await loadQuizData(courseId, lessonId, quizPayload);
		return form.quizLanded;
	}

	function addQuizQuestion() {
		form.quizQuestions = [
			...form.quizQuestions,
			{
				question_text: '',
				question_type: 'multiple_choice',
				options: [
					{ text: '', is_correct: true },
					{ text: '', is_correct: false }
				],
				explanation: '',
				points: 10,
				sort_order: form.quizQuestions.length
			}
		];
	}

	function removeQuizQuestion(index: number) {
		form.quizQuestions = form.quizQuestions.filter((_, i) => i !== index);
	}

	function addQuizOption(questionIndex: number) {
		const q = form.quizQuestions[questionIndex];
		if (q.options.length >= 6) return;
		q.options = [...q.options, { text: '', is_correct: false }];
		form.quizQuestions = [...form.quizQuestions];
	}

	function removeQuizOption(questionIndex: number, optionIndex: number) {
		const q = form.quizQuestions[questionIndex];
		if (q.options.length <= 2) return;
		q.options = q.options.filter((_, i) => i !== optionIndex);
		if (!q.options.some((o) => o.is_correct)) {
			q.options[0].is_correct = true;
		}
		form.quizQuestions = [...form.quizQuestions];
	}

	function setCorrectOption(questionIndex: number, optionIndex: number) {
		const q = form.quizQuestions[questionIndex];
		q.options = q.options.map((o, i) => ({ ...o, is_correct: i === optionIndex }));
		form.quizQuestions = [...form.quizQuestions];
	}

	function setQuestionType(questionIndex: number, type: 'multiple_choice' | 'true_false') {
		const q = form.quizQuestions[questionIndex];
		q.question_type = type;
		if (type === 'true_false') {
			q.options = [
				{ text: 'True', is_correct: true },
				{ text: 'False', is_correct: false }
			];
		} else if (q.options.length < 2) {
			q.options = [
				{ text: '', is_correct: true },
				{ text: '', is_correct: false }
			];
		}
		form.quizQuestions = [...form.quizQuestions];
	}

	function moveQuizQuestion(index: number, direction: -1 | 1) {
		const newIndex = index + direction;
		if (newIndex < 0 || newIndex >= form.quizQuestions.length) return;
		const items = [...form.quizQuestions];
		[items[index], items[newIndex]] = [items[newIndex], items[index]];
		form.quizQuestions = items;
	}

	// The lesson fields on screen, in the form they're stored.
	function lessonDraft() {
		return {
			title: form.lessonTitle.trim(),
			content_type: form.lessonContentType,
			video_url: form.lessonVideoUrl.trim(),
			content: form.lessonContent.trim(),
			estimated_minutes: form.lessonEstimatedMinutes,
			is_preview: form.lessonIsPreview
		};
	}

	function lessonMatches(stored: Lesson, intent: ReturnType<typeof lessonDraft>) {
		return (
			stored.title === intent.title &&
			stored.content_type === intent.content_type &&
			stored.video_url === intent.video_url &&
			stored.content === intent.content &&
			stored.estimated_minutes === intent.estimated_minutes &&
			stored.is_preview === intent.is_preview
		);
	}

	// requestKey must be null: with one, PocketBase swaps the caller's signal for its own.
	function lessonWriteOptions(files: File[]) {
		return {
			requestKey: null,
			signal: AbortSignal.timeout(files.length ? UPLOAD_TIMEOUT_MS : WRITE_TIMEOUT_MS)
		};
	}

	// Creates this form's lesson once. A create that may have landed is found by its ID, so
	// pressing Save again can't add a second lesson or send its attachments twice.
	async function createDraftLesson(formData: FormData, files: File[], isCurrent: () => boolean) {
		const id = form.lessonDraftId;
		const records = pb.collection('lessons');
		formData.append('id', id);
		if (form.lessonCreateSent) {
			const lesson = await findDraftRecord<Lesson>(records, id);
			if (lesson) return { lesson, readBack: true };
			if (!isCurrent()) return null;
		}

		form.lessonCreateSent = files;
		try {
			const lesson = await records.create<Lesson>(formData, lessonWriteOptions(files));
			return { lesson, readBack: false };
		} catch (err) {
			if (!mayHaveLanded(err)) {
				if (isCurrent()) form.lessonCreateSent = null;
				throw err;
			}
			const lesson = await findDraftRecord<Lesson>(records, id);
			if (!lesson) throw err;
			return { lesson, readBack: true };
		}
	}

	const saveLesson = curriculumWrite(async () => {
		if (!form.lessonTitle.trim() || !form.showLessonForm || !course.current) return;
		const isQuiz = form.lessonContentType === 'quiz';
		if (isQuiz && !form.quizReady) {
			toasts.add('error', get(t)('admin.courses.quiz_read_failed'));
			return;
		}
		if (
			isQuiz &&
			(form.quizQuestions.length === 0 || form.quizQuestions.some((q) => !q.question_text.trim()))
		) {
			toasts.add('error', get(t)('admin.courses.quiz_needs_question'));
			return;
		}

		const courseId = course.current.id;
		const moduleId = form.showLessonForm;
		const existingLesson = form.editingLesson?.lesson;
		const formRun = form.lessonFormRun;
		const isCurrent = () => formRun === form.lessonFormRun;
		const files = Array.from(form.lessonAttachmentFiles ?? []);
		// This press writes only what's captured here, before anything awaits.
		const lessonIntent = lessonDraft();
		const quizIntent = isQuiz ? quizDraft() : null;
		const quizIdAtPress = form.quizId;
		// An earlier create that may have landed carried these files, not this press's.
		const sent = form.lessonCreateSent ?? files;
		let issue: typeof form.lessonCreateIssue = '';

		course.saving = true;
		form.lessonFormLocked = true;
		form.lessonSavingId = existingLesson?.id ?? form.lessonDraftId;
		form.quizSaveIssue = '';
		if (isQuiz) form.quizDraftHeld = true;
		try {
			const formData = new FormData();
			formData.append('title', lessonIntent.title);
			formData.append('content_type', lessonIntent.content_type);
			formData.append('video_url', lessonIntent.video_url);
			formData.append('content', lessonIntent.content);
			formData.append('estimated_minutes', String(lessonIntent.estimated_minutes));
			formData.append('is_preview', String(lessonIntent.is_preview));
			formData.append(
				'sort_order',
				String(
					form.editingLesson
						? form.editingLesson.lesson.sort_order
						: (form.courseLessons[form.showLessonForm]?.length || 0) + 1
				)
			);
			formData.append('module', form.showLessonForm);

			for (const file of files) formData.append('attachments', file);

			let savedLessonId: string;
			if (existingLesson) {
				await pb
					.collection('lessons')
					.update(existingLesson.id, formData, lessonWriteOptions(files));
				savedLessonId = existingLesson.id;
			} else {
				const created = await createDraftLesson(formData, files, isCurrent);
				if (!created) return;
				savedLessonId = created.lesson.id;
				if (isCurrent()) {
					// The next save must update this lesson, and a new lesson can't have a quiz yet.
					form.editingLesson = { lesson: created.lesson, moduleId };
					form.quizLessonId = savedLessonId;
				}
				// That came from an earlier press, so only the owner's next Save may replace it.
				const sameFiles =
					files.length === sent.length && files.every((file, i) => file === sent[i]);
				if (created.readBack && !(sameFiles && lessonMatches(created.lesson, lessonIntent))) {
					if (!isCurrent()) toasts.add('error', get(t)('admin.courses.error_save_lesson'));
					else {
						if (sameFiles) clearLessonFiles();
						issue = 'differs';
					}
					if (course.current?.id === courseId) await loadCurriculum(courseId);
					await loadCourses();
					return;
				}
			}

			if (
				quizIntent &&
				!(await saveQuizData(courseId, savedLessonId, quizIntent, quizIdAtPress, isCurrent))
			) {
				if (isCurrent()) {
					// These files are stored now, so a retry shouldn't send them again.
					clearLessonFiles();
					if (!form.quizSaveIssue) form.quizSaveIssue = 'partial';
				} else {
					toasts.add('error', get(t)('admin.courses.error_save_lesson'));
				}
				if (course.current?.id === courseId) await loadCurriculum(courseId);
				await loadCourses();
				return;
			}

			toasts.add(
				'success',
				get(t)(existingLesson ? 'admin.courses.lesson_updated' : 'admin.courses.lesson_created')
			);
			if (isCurrent()) closeLessonForm();
			if (course.current?.id === courseId) await loadCurriculum(courseId);
			await loadCourses();
		} catch (err) {
			console.error('Failed to save lesson:', err);
			if (err instanceof DraftReadError && isCurrent()) issue = 'unknown';
			else toasts.add('error', get(t)('admin.courses.error_save_lesson'));
			// An update that timed out may still have landed, and the rows should show it.
			if (existingLesson && mayHaveLanded(err) && course.current?.id === courseId) {
				await loadCurriculum(courseId);
			}
		} finally {
			if (isCurrent()) form.lessonCreateIssue = issue;
			course.saving = false;
			form.lessonFormLocked = false;
			form.lessonSavingId = null;
		}
	});

	const deleteLesson = curriculumWrite(async (lesson: Lesson) => {
		if (!course.current) return;
		// The dialog and the delete both wait, and the open course can change during either.
		const courseId = course.current.id;
		const path = `modules/${lesson.module}/lessons/${lesson.id}`;

		const confirmed = await confirm({
			title: get(t)('admin.courses.delete_lesson'),
			message: get(t)('admin.courses.delete_lesson_confirm'),
			confirmText: get(t)('admin.courses.confirm_delete'),
			danger: true
		});
		if (!confirmed) return;

		await deleteCurriculumItem(
			courseId,
			path,
			{
				deleted: 'admin.courses.lesson_deleted',
				failed: 'admin.courses.error_delete_lesson',
				refused: 'admin.courses.error_delete_lesson_attempts'
			},
			() => {
				if (form.editingLesson?.lesson.id === lesson.id) closeLessonForm();
			}
		);
	});

	const moveLesson = curriculumWrite(
		async (lesson: Lesson, moduleId: string, direction: 'up' | 'down') => {
			if (!course.current) return;

			const moduleLessons = form.courseLessons[moduleId] || [];
			const currentIndex = moduleLessons.findIndex((l) => l.id === lesson.id);
			if (currentIndex === -1) return;
			if (direction === 'up' && currentIndex === 0) return;
			if (direction === 'down' && currentIndex === moduleLessons.length - 1) return;

			const targetIndex = direction === 'up' ? currentIndex - 1 : currentIndex + 1;
			const saved = await saveCurriculumOrder(
				'lessons',
				moveRow(moduleLessons, currentIndex, targetIndex),
				course.current.id,
				() => form.courseLessons[moduleId] || []
			);
			if (!saved) return;
			// Announce the new position (1-based) for screen-reader users.
			form.reorderAnnouncer?.announce(
				get(t)('admin.courses.lesson_moved_announce', {
					values: { title: lesson.title, position: targetIndex + 1, total: moduleLessons.length }
				})
			);
		}
	);

	return {
		form,
		loadCurriculum,
		clearCurriculum,
		retryCurriculum,
		toggleModuleExpand,
		toggleLessonExpand,
		openNewModuleForm,
		openEditModuleForm,
		closeModuleForm,
		saveModule,
		deleteModule,
		moveModule,
		openNewLessonForm,
		openEditLessonForm,
		closeLessonForm,
		retryQuiz,
		addQuizQuestion,
		removeQuizQuestion,
		addQuizOption,
		removeQuizOption,
		setCorrectOption,
		setQuestionType,
		moveQuizQuestion,
		saveLesson,
		deleteLesson,
		moveLesson
	};
}
