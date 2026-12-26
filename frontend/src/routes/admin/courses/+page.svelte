<script lang="ts">
	import CourseEditorTabs from './CourseEditorTabs.svelte';
	import CourseContentTab from './CourseContentTab.svelte';
	import CourseCurriculum from './CourseCurriculum.svelte';
	import CourseStudents from './CourseStudents.svelte';
	import CourseSettings from './CourseSettings.svelte';
	import CourseDetails from './CourseDetails.svelte';
	import CourseList from './CourseList.svelte';
	import { preventDefault } from 'svelte/legacy';
	import { onMount } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { goto } from '$app/navigation';
	import { t } from 'svelte-i18n';
	import { toasts, confirm } from '$lib/stores';
	import { brandName, hasFeature } from '$lib/stores/plan';
	import { createAutosave } from '$lib/stores/autosave';
	import { createFilterState } from '$lib/admin/filterState.svelte';
	import { pruneSelection, toggleSelection } from '$lib/admin/selection';
	import { createBulkActions } from '$lib/admin/bulk-mutation';
	import { createListLoader } from '$lib/admin/list-load';
	import {
		DraftReadError,
		findDraftRecord,
		isRecordId,
		mayHaveLanded,
		newRecordId
	} from '$lib/admin/create-record';
	import ListLoadStatus from '$components/admin/ListLoadStatus.svelte';
	import AutosaveRecoveryBanner from '$components/admin/AutosaveRecoveryBanner.svelte';
	import BulkActionBar from '$components/admin/BulkActionBar.svelte';
	import AdminFilters from '$components/admin/AdminFilters.svelte';
	import { createCurriculum } from './curriculum.svelte';
	import { WRITE_TIMEOUT_MS, UPLOAD_TIMEOUT_MS, isRecord } from './course-data';
	import { pb } from '$lib/pocketbase';
	import { readAllRecords } from '$lib/admin/read-all-records';

	const hasCourses = hasFeature('courses');

	import type { Course, Lesson, Module, Student, EnrollmentStats } from './types';
	let courses: Course[] = $state([]);
	let allModules: Module[] = $state([]);
	let allLessons: Lesson[] = $state([]);
	const listLoad = createListLoader('courses');
	const bulk = createBulkActions(listLoad, {
		records: () => pb.collection('courses'),
		items: () => courses,
		reload: loadCourses,
		finish: (remaining) => {
			selectedIds = remaining;
			selectMode = remaining.size > 0;
		}
	});
	let loading = $derived($listLoad.loading && !$listLoad.loaded);
	let listLocked = $derived($listLoad.mutating || $listLoad.failed || $listLoad.loading);
	let showForm = $state(false);
	let activeTab: 'content' | 'curriculum' | 'settings' | 'details' | 'students' = $state('content');
	let editingCourse: Course | null = $state(null);

	// Select mode
	let selectMode = $state(false);
	let selectedIds: Set<string> = $state(new Set());

	// Filters
	const filterStore = createFilterState({
		enableSearch: true,
		enableVisibilityFilter: true,
		enableDraftFilter: true,
		enableTagFilter: false,
		searchPlaceholder: 'Search courses...'
	});
	let showAdvancedFilters = $state(false);

	let filteredCourses = $derived(
		filterStore.filterItems(
			courses,
			(course) =>
				`${course.title} ${course.description || ''} ${(course.tags || []).join(' ')} ${course.instructor_name || ''}`,
			(course) => course.visibility,
			(course) => course.is_draft,
			() => []
		)
	);

	// Autosave
	const autosave = createAutosave<ReturnType<typeof getFormData>>('admin-courses', {
		saveDelay: 1500
	});
	let showRecoveryBanner = $state(false);
	let recoveryData: { savedAt: number; isEditing: boolean } | null = $state(null);

	// Form fields
	let title = $state('');
	let slug = $state('');
	let description = $state('');
	let coverImageFile: FileList | null = $state(null);
	let coverImageLibraryUrl = $state('');
	let clearCoverImage = $state(false);
	let instructorName = $state('');
	let instructorBio = $state('');
	// Read-only: shown so an imported paid course is flagged. Never sent on save.
	let accessTier: 'free' | 'paid' = $state('free');
	let difficulty: 'beginner' | 'intermediate' | 'advanced' = $state('beginner');
	let estimatedHours = $state(0);
	let tags: string[] = $state([]);
	let tagInput = $state('');
	let learningOutcomes: string[] = $state([]);
	let outcomeInput = $state('');
	let visibility: 'public' | 'unlisted' | 'private' = $state('public');
	let isDraft = $state(true);
	let sequentialAccess = $state(false);
	let enableProgress = $state(true);
	let showProgressBar = $state(true);
	let requireEnrollment = $state(false);
	let enableCertificates = $state(true);
	let saving = $state(false);
	let courseFormRun = 0;
	let courseFormLocked = $state(false);
	let courseSavingId: string | null = $state(null);
	let courseDraftId = newRecordId();
	let courseCreateSent = false;
	let courseCreateIssue: '' | 'unknown' | 'differs' = $state('');

	const curriculum = createCurriculum(listLoad, loadCourses, {
		get current() {
			return editingCourse;
		},
		get saving() {
			return saving;
		},
		set saving(value: boolean) {
			saving = value;
		}
	});
	const { loadCurriculum, clearCurriculum } = curriculum;

	// Enrollment dashboard
	let showStudents = $state(true);
	let loadingStudents = $state(false);
	let studentsCourseId: string | null = $state(null);
	let studentsFailed = $state(false);
	let students: Student[] = $state([]);
	let enrollmentStats: EnrollmentStats | null = $state(null);

	function isEnrollment(value: unknown): value is {
		students: typeof students;
		stats: NonNullable<typeof enrollmentStats>;
	} {
		if (!isRecord(value) || !Array.isArray(value.students) || !isRecord(value.stats)) return false;
		const stats = value.stats;
		return (
			['total_enrolled', 'completed', 'average_progress', 'completion_rate'].every(
				(key) => typeof stats[key] === 'number'
			) &&
			value.students.every(
				(student) =>
					isRecord(student) &&
					typeof student.email === 'string' &&
					typeof student.progress_percent === 'number' &&
					typeof student.lessons_completed === 'number' &&
					typeof student.total_lessons === 'number'
			)
		);
	}

	function getFormData() {
		return {
			title,
			slug,
			description,
			instructorName,
			instructorBio,
			difficulty,
			estimatedHours,
			tags,
			learningOutcomes,
			visibility,
			isDraft,
			sequentialAccess,
			enableProgress,
			showProgressBar,
			requireEnrollment,
			enableCertificates,
			coverImageLibraryUrl,
			draftId: editingCourse ? undefined : courseDraftId
		};
	}

	function restoreFromDraft(data: Partial<ReturnType<typeof getFormData>>) {
		courseFormRun += 1;
		courseDraftId = isRecordId(data.draftId) ? data.draftId : newRecordId();
		// A restored draft may already have reached the server before a lost response.
		courseCreateSent = isRecordId(data.draftId);
		courseCreateIssue = '';
		title = data.title || '';
		slug = data.slug || '';
		description = data.description || '';
		instructorName = data.instructorName || '';
		instructorBio = data.instructorBio || '';
		difficulty = data.difficulty || 'beginner';
		estimatedHours = data.estimatedHours || 0;
		tags = data.tags || [];
		learningOutcomes = data.learningOutcomes || [];
		visibility = data.visibility || 'public';
		isDraft = data.isDraft !== false;
		sequentialAccess = data.sequentialAccess || false;
		enableProgress = data.enableProgress !== false;
		showProgressBar = data.showProgressBar !== false;
		requireEnrollment = data.requireEnrollment || false;
		enableCertificates = data.enableCertificates !== false;
		coverImageLibraryUrl = data.coverImageLibraryUrl || '';
	}

	function handleFormChange() {
		if (showForm) {
			autosave.save(getFormData(), !!editingCourse, editingCourse?.id);
		}
	}

	onMount(() => {
		if (!$hasCourses) {
			goto('/admin');
		} else {
			loadCourses();
			checkRecoveryDraft();
		}
	});

	afterNavigate(({ shallow, type }) => {
		if (shallow && type === 'goto') return;

		courseFormRun += 1;
		courseFormLocked = false;
		showForm = false;
		editingCourse = null;
		selectMode = false;
		selectedIds = new Set();
		checkRecoveryDraft();
	});

	// The admin layout may mount this page after the initial navigation callback.
	function checkRecoveryDraft() {
		const draft = autosave.loadDraft();
		if (
			draft?.data &&
			Object.values(draft.data).some(
				(v) => v !== '' && v !== false && v !== 0 && !(Array.isArray(v) && v.length === 0)
			)
		) {
			recoveryData = { savedAt: draft.savedAt, isEditing: draft.isEditing || false };
			showRecoveryBanner = true;
		} else {
			showRecoveryBanner = false;
			recoveryData = null;
		}
	}

	function loadCourses() {
		return listLoad.load(
			(_requestKey, signal) =>
				Promise.all([
					readAllRecords<Course>('courses', { sort: 'sort_order', perPage: '500' }, signal),
					readAllRecords<Module>('modules', { sort: 'sort_order', perPage: '500' }, signal),
					readAllRecords<Lesson>('lessons', { sort: 'sort_order', perPage: '500' }, signal)
				]),
			([courseRecords, moduleRecords, lessonRecords]) => {
				courses = courseRecords;
				allModules = moduleRecords;
				allLessons = lessonRecords;
			}
		);
	}

	function resetForm() {
		courseFormRun += 1;
		courseFormLocked = false;
		courseDraftId = newRecordId();
		courseCreateSent = false;
		courseCreateIssue = '';
		title = '';
		slug = '';
		description = '';
		coverImageFile = null;
		coverImageLibraryUrl = '';
		clearCoverImage = false;
		instructorName = '';
		instructorBio = '';
		accessTier = 'free';
		difficulty = 'beginner';
		estimatedHours = 0;
		tags = [];
		tagInput = '';
		learningOutcomes = [];
		outcomeInput = '';
		visibility = 'public';
		isDraft = true;
		sequentialAccess = false;
		enableProgress = true;
		showProgressBar = true;
		requireEnrollment = false;
		enableCertificates = true;
		editingCourse = null;
		activeTab = 'content';
		clearCurriculum();
		clearStudents();
	}

	function openNewForm() {
		resetForm();
		showForm = true;
		showRecoveryBanner = false;
	}

	function handleRestoreDraft() {
		if (!listLoad.canMutate()) return;
		const draft = autosave.loadDraft();
		if (draft?.data) {
			restoreFromDraft(draft.data);
			if (draft.isEditing && draft.editingId) {
				const course = courses.find((c) => c.id === draft.editingId);
				if (course) {
					editingCourse = course;
					clearCurriculum();
					clearStudents();
					loadCurriculum(course.id);
				}
			}
			showForm = true;
		}
		showRecoveryBanner = false;
	}

	function handleDismissDraft() {
		autosave.clearDraft();
		showRecoveryBanner = false;
		recoveryData = null;
	}

	async function openEditForm(course: Course) {
		if (course.id === courseSavingId) return;
		courseFormRun += 1;
		courseFormLocked = false;
		courseCreateIssue = '';
		clearCurriculum();
		editingCourse = course;
		clearStudents();
		title = course.title;
		slug = course.slug || '';
		description = course.description || '';
		coverImageFile = null;
		coverImageLibraryUrl = course.cover_image_library_url || '';
		clearCoverImage = false;
		instructorName = course.instructor_name || '';
		instructorBio = course.instructor_bio || '';
		accessTier = course.access_tier || 'free';
		difficulty = course.difficulty || 'beginner';
		estimatedHours = course.estimated_hours || 0;
		tags = course.tags || [];
		learningOutcomes = course.learning_outcomes || [];
		visibility = course.visibility || 'public';
		isDraft = course.is_draft !== false;
		sequentialAccess = course.sequential_access || false;
		enableProgress = course.enable_progress !== false;
		showProgressBar = course.show_progress_bar !== false;
		requireEnrollment = course.require_enrollment || false;
		enableCertificates = course.enable_certificates !== false;
		showForm = true;

		await loadCurriculum(course.id);
	}

	function closeForm() {
		showForm = false;
		resetForm();
		autosave.clearDraft();
	}

	function generateSlug() {
		slug = title
			.toLowerCase()
			.replace(/[^a-z0-9]+/g, '-')
			.replace(/^-|-$/g, '');
	}

	function addTag() {
		const tag = tagInput.trim();
		if (tag && !tags.includes(tag)) {
			tags = [...tags, tag];
		}
		tagInput = '';
	}

	function removeTag(tag: string) {
		tags = tags.filter((t) => t !== tag);
	}

	function handleTagKeydown(event: KeyboardEvent) {
		if (event.key === 'Enter') {
			event.preventDefault();
			addTag();
		}
	}

	function addOutcome() {
		const outcome = outcomeInput.trim();
		if (outcome && !learningOutcomes.includes(outcome)) {
			learningOutcomes = [...learningOutcomes, outcome];
		}
		outcomeInput = '';
	}

	function removeOutcome(outcome: string) {
		learningOutcomes = learningOutcomes.filter((o) => o !== outcome);
	}

	function handleOutcomeKeydown(event: KeyboardEvent) {
		if (event.key === 'Enter') {
			event.preventDefault();
			addOutcome();
		}
	}

	function courseWriteOptions(files: File[]) {
		return {
			requestKey: null,
			signal: AbortSignal.timeout(files.length ? UPLOAD_TIMEOUT_MS : WRITE_TIMEOUT_MS)
		};
	}

	async function createDraftCourse(formData: FormData, files: File[], isCurrent: () => boolean) {
		const id = courseDraftId;
		const records = pb.collection('courses');
		formData.append('id', id);
		if (courseCreateSent) {
			const course = await findDraftRecord<Course>(records, id);
			if (course) return { course, readBack: true };
			if (!isCurrent()) return null;
		}

		courseCreateSent = true;
		try {
			const course = await records.create<Course>(formData, courseWriteOptions(files));
			return { course, readBack: false };
		} catch (err) {
			if (!mayHaveLanded(err)) {
				if (isCurrent()) courseCreateSent = false;
				throw err;
			}
			const course = await findDraftRecord<Course>(records, id);
			if (!course) throw err;
			return { course, readBack: true };
		}
	}

	function courseMatches(stored: Course, intent: ReturnType<typeof getFormData>, files: File[]) {
		return (
			files.length === 0 &&
			stored.title === intent.title.trim() &&
			stored.slug === intent.slug.trim() &&
			(stored.description || '') === intent.description.trim() &&
			(stored.instructor_name || '') === intent.instructorName.trim() &&
			(stored.instructor_bio || '') === intent.instructorBio.trim() &&
			stored.difficulty === intent.difficulty &&
			(stored.estimated_hours || 0) === intent.estimatedHours &&
			JSON.stringify(stored.tags || []) === JSON.stringify(intent.tags) &&
			JSON.stringify(stored.learning_outcomes || []) === JSON.stringify(intent.learningOutcomes) &&
			stored.visibility === intent.visibility &&
			stored.is_draft === intent.isDraft &&
			stored.sequential_access === intent.sequentialAccess &&
			stored.enable_progress === intent.enableProgress &&
			stored.show_progress_bar === intent.showProgressBar &&
			stored.require_enrollment === intent.requireEnrollment &&
			stored.enable_certificates === intent.enableCertificates &&
			(stored.cover_image_library_url || '') === intent.coverImageLibraryUrl
		);
	}

	const handleSubmit = listLoad.exclusive(async () => {
		if (!title.trim()) {
			toasts.add('error', $t('admin.courses.error_title_required'));
			return;
		}
		if (!slug.trim()) {
			toasts.add('error', $t('admin.courses.error_slug_required'));
			return;
		}

		const existingCourse = editingCourse;
		const formRun = courseFormRun;
		const isCurrent = () => formRun === courseFormRun;
		const intent = getFormData();
		const files = coverImageFile?.length ? [coverImageFile[0]] : [];
		let issue: typeof courseCreateIssue = '';
		saving = true;
		courseFormLocked = true;
		courseSavingId = existingCourse?.id ?? courseDraftId;
		try {
			const formData = new FormData();
			formData.append('title', intent.title.trim());
			formData.append('slug', intent.slug.trim());
			formData.append('description', intent.description.trim());
			formData.append('instructor_name', intent.instructorName.trim());
			formData.append('instructor_bio', intent.instructorBio.trim());
			// Course sales are Facet Cloud-only. New courses are free; an existing
			// course's tier and price are left exactly as stored, so an imported
			// paid course is never silently made free.
			if (!existingCourse) {
				formData.append('access_tier', 'free');
				formData.append('price', '0');
			}

			formData.append('difficulty', intent.difficulty);
			formData.append('estimated_hours', String(intent.estimatedHours));
			formData.append('tags', JSON.stringify(intent.tags));
			formData.append('learning_outcomes', JSON.stringify(intent.learningOutcomes));
			formData.append('visibility', intent.visibility);
			formData.append('is_draft', String(intent.isDraft));
			formData.append('sequential_access', String(intent.sequentialAccess));
			formData.append('enable_progress', String(intent.enableProgress));
			formData.append('show_progress_bar', String(intent.showProgressBar));
			formData.append('require_enrollment', String(intent.requireEnrollment));
			formData.append('enable_certificates', String(intent.enableCertificates));

			if (files.length) {
				formData.append('cover_image', files[0]);
				formData.append('cover_image_library_url', '');
			} else if (clearCoverImage && existingCourse?.cover_image) {
				formData.append('cover_image', '');
				formData.append('cover_image_library_url', intent.coverImageLibraryUrl || '');
			} else {
				formData.append('cover_image_library_url', intent.coverImageLibraryUrl || '');
			}

			let savedCourse = existingCourse;
			if (existingCourse) {
				await pb
					.collection('courses')
					.update(existingCourse.id, formData, courseWriteOptions(files));
			} else {
				const created = await createDraftCourse(formData, files, isCurrent);
				if (!created) return;
				savedCourse = created.course;
				if (isCurrent()) {
					editingCourse = created.course;
					if (created.readBack && !courseMatches(created.course, intent, files)) issue = 'differs';
				}
			}

			toasts.add('success', $t('admin.courses.saved'));
			if (isCurrent() && savedCourse && !issue) autosave.clearDraft();
			if (savedCourse && editingCourse?.id === savedCourse.id) await loadCurriculum(savedCourse.id);
			await loadCourses();
		} catch (err: unknown) {
			console.error('Failed to save course:', err);
			if (err instanceof DraftReadError && isCurrent()) issue = 'unknown';
			else {
				const error = err as { data?: { data?: { slug?: { message?: string } } } };
				if (error.data?.data?.slug?.message) {
					toasts.add('error', $t('admin.courses.error_slug_exists'));
				} else {
					toasts.add('error', $t('admin.courses.error_save'));
				}
			}
		} finally {
			if (isCurrent()) courseCreateIssue = issue;
			saving = false;
			courseFormLocked = false;
			courseSavingId = null;
		}
	});

	const deleteCourse = listLoad.exclusive(async (course: Course) => {
		const confirmed = await confirm({
			title: $t('admin.courses.delete_course'),
			message: $t('admin.courses.delete_course_confirm'),
			confirmText: $t('admin.courses.confirm_delete'),
			danger: true
		});
		if (!confirmed) return;

		try {
			await pb.collection('courses').delete(course.id);
			toasts.add('success', $t('admin.courses.deleted'));
			if (editingCourse?.id === course.id) {
				closeForm();
			}
			await loadCourses();
		} catch (err) {
			console.error('Failed to delete course:', err);
			toasts.add('error', $t('admin.courses.error_delete'));
		}
	});

	const togglePublish = listLoad.exclusive(async (course: Course) => {
		try {
			const newDraftState = !course.is_draft;
			await pb.collection('courses').update(course.id, { is_draft: newDraftState });
			toasts.add(
				'success',
				newDraftState ? $t('admin.courses.unpublished') : $t('admin.courses.published')
			);
			await loadCourses();
		} catch (err) {
			console.error('Failed to toggle publish:', err);
			toasts.add('error', $t('admin.courses.error_save'));
		}
	});

	function getCourseModuleCount(courseId: string): number {
		return allModules.filter((m) => m.course === courseId).length;
	}

	function getCourseLessonCount(courseId: string): number {
		return allLessons.filter((l) => {
			const mod = allModules.find((m) => m.id === l.module);
			return mod?.course === courseId;
		}).length;
	}

	// Select mode
	$effect(() => {
		const visibleSelection = pruneSelection(
			selectedIds,
			filteredCourses.map((course) => course.id)
		);
		if (visibleSelection !== selectedIds) selectedIds = visibleSelection;
	});

	function toggleSelectMode() {
		selectMode = !selectMode;
		if (!selectMode) selectedIds = new Set();
	}

	function toggleSelect(id: string) {
		selectedIds = toggleSelection(selectedIds, id);
	}

	function selectAll() {
		selectedIds = new Set(filteredCourses.map((course) => course.id));
	}

	function clearSelection() {
		selectedIds = new Set();
	}

	function bulkSetVisibility(visibility: 'public' | 'unlisted' | 'private') {
		return bulk.setVisibility(Array.from(selectedIds), visibility);
	}

	function bulkDelete() {
		const ids = Array.from(selectedIds);
		return bulk.delete(ids, () =>
			confirm({
				title: $t('admin.courses.delete_course'),
				message: $t('admin.courses.bulk_delete_confirm', { values: { count: ids.length } }),
				confirmText: $t('admin.courses.confirm_delete'),
				danger: true
			})
		);
	}

	function clearStudents() {
		listLoad.cancelRead('students');
		studentsCourseId = null;
		studentsFailed = false;
		loadingStudents = false;
		students = [];
		enrollmentStats = null;
	}

	function loadStudents(courseId: string) {
		loadingStudents = true;
		studentsFailed = false;
		return listLoad.read(
			'students',
			async (_requestKey, signal) => {
				const response = await fetch(`/api/admin/courses/${courseId}/students`, {
					headers: pb.authStore.isValid ? { Authorization: `Bearer ${pb.authStore.token}` } : {},
					signal
				});
				if (!response.ok) throw new Error(`Enrollment read failed (${response.status})`);
				const data: unknown = await response.json();
				if (!isEnrollment(data)) throw new Error('Invalid enrollment response');
				return data;
			},
			(data) => {
				students = data.students;
				enrollmentStats = data.stats;
				studentsCourseId = courseId;
				loadingStudents = false;
			},
			(err) => {
				console.error('Failed to load students:', err);
				studentsFailed = true;
				loadingStudents = false;
			}
		);
	}

	// Auto-load students when switching to students tab
	$effect(() => {
		if (
			activeTab === 'students' &&
			editingCourse &&
			!loadingStudents &&
			!studentsFailed &&
			studentsCourseId !== editingCourse.id
		) {
			loadStudents(editingCourse.id);
		}
	});
</script>

<svelte:head>
	<title>{$t('admin.courses.page_title')} | {$brandName}</title>
</svelte:head>

<div class="max-w-6xl mx-auto">
	{#if showRecoveryBanner && recoveryData && $listLoad.loaded && !$listLoad.loading && !$listLoad.failed}
		<AutosaveRecoveryBanner
			savedAt={recoveryData.savedAt}
			isEditing={recoveryData.isEditing}
			visible={true}
			on:restore={handleRestoreDraft}
			on:dismiss={handleDismissDraft}
		/>
	{/if}

	{#if selectMode}
		<fieldset class="contents" disabled={listLocked}>
			<BulkActionBar
				selectedCount={selectedIds.size}
				totalCount={filteredCourses.length}
				on:selectAll={selectAll}
				on:clearSelection={clearSelection}
				on:setVisibility={(e) => bulkSetVisibility(e.detail)}
				on:delete={bulkDelete}
				on:cancel={toggleSelectMode}
			/>
		</fieldset>
	{/if}

	<div class="flex items-center justify-between mb-8">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">
				{$t('admin.courses.list_title')}
			</h1>
			<p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
				{$t('admin.courses.course_count', { values: { count: courses.length } })}
			</p>
		</div>
		<div class="flex items-center gap-2">
			{#if courses.length > 0 && !showForm}
				<button
					class="btn {selectMode ? 'btn-secondary' : 'btn-ghost'}"
					disabled={$listLoad.mutating}
					onclick={toggleSelectMode}
				>
					{selectMode ? $t('admin.courses.cancel') : $t('admin.courses.select')}
				</button>
			{/if}
			{#if !showForm}
				<button class="btn btn-primary" disabled={$listLoad.failed} onclick={openNewForm}>
					{$t('admin.courses.new_course')}
				</button>
			{/if}
		</div>
	</div>

	{#if !showForm}
		<AdminFilters bind:showAdvanced={showAdvancedFilters} {filterStore} availableTags={[]} />
	{/if}

	<ListLoadStatus
		status={$listLoad}
		label={$t('admin.courses.list_title').toLowerCase()}
		onretry={loadCourses}
	/>

	{#if loading}
		<div class="card p-8 text-center">
			<div class="animate-pulse">{$t('admin.courses.loading')}</div>
		</div>
	{:else if showForm}
		<!-- Course Editor - tabbed layout -->
		<form onsubmit={preventDefault(handleSubmit)} oninput={handleFormChange} class="space-y-0">
			<CourseEditorTabs
				bind:activeTab
				{editingCourse}
				curriculumCourseId={curriculum.form.curriculumCourseId}
				moduleCount={curriculum.form.courseModules.length}
				{closeForm}
			/>

			<!-- Tab panels -->
			<fieldset class="contents" disabled={courseFormLocked}>
				<div class="space-y-6 mt-0">
					<CourseContentTab
						{activeTab}
						{editingCourse}
						bind:title
						bind:slug
						bind:description
						bind:coverImageFile
						bind:coverImageLibraryUrl
						bind:clearCoverImage
						{generateSlug}
						{handleFormChange}
					/>

					<CourseCurriculum
						{activeTab}
						{editingCourse}
						courseTitle={title}
						{saving}
						editor={curriculum}
					/>
					<CourseStudents
						{activeTab}
						{editingCourse}
						bind:showStudents
						{studentsFailed}
						{loadingStudents}
						{studentsCourseId}
						{enrollmentStats}
						{students}
						{loadStudents}
					/>

					<CourseSettings
						{activeTab}
						{accessTier}
						bind:visibility
						bind:isDraft
						bind:sequentialAccess
						bind:enableProgress
						bind:showProgressBar
						bind:requireEnrollment
						bind:enableCertificates
					/>

					<CourseDetails
						{activeTab}
						bind:difficulty
						bind:estimatedHours
						bind:instructorName
						bind:instructorBio
						bind:tags
						bind:tagInput
						bind:learningOutcomes
						bind:outcomeInput
						{removeTag}
						{handleTagKeydown}
						{addTag}
						{removeOutcome}
						{handleOutcomeKeydown}
						{addOutcome}
					/>
				</div>

				<!-- /Tab panels -->
			</fieldset>
			{#if courseCreateIssue}
				<div role="alert" class="rounded-lg border border-red-300 dark:border-red-700 p-3 mt-4">
					<p class="text-sm text-red-700 dark:text-red-300">
						{$t(
							courseCreateIssue === 'unknown'
								? 'admin.courses.course_create_unknown'
								: 'admin.courses.course_create_differs'
						)}
					</p>
				</div>
			{/if}
			<!-- Sticky form actions -->
			<div
				class="sticky bottom-0 z-10 bg-white/80 dark:bg-gray-900/80 backdrop-blur-sm border-t border-gray-200 dark:border-gray-700 -mx-6 px-6 py-3 mt-6 rounded-b-lg flex items-center justify-between"
			>
				<div class="flex items-center gap-3">
					<button type="button" class="btn btn-ghost" onclick={closeForm}>
						{$t('admin.courses.back_to_list')}
					</button>
					{#if editingCourse}
						<button
							type="button"
							class="btn btn-danger-ghost"
							onclick={() => editingCourse && deleteCourse(editingCourse)}
						>
							{$t('admin.courses.delete_course')}
						</button>
					{/if}
				</div>
				<button type="submit" class="btn btn-primary" disabled={saving || $listLoad.failed}>
					{#if saving}
						<svg class="animate-spin -ml-1 mr-2 h-4 w-4" fill="none" viewBox="0 0 24 24">
							<circle
								class="opacity-25"
								cx="12"
								cy="12"
								r="10"
								stroke="currentColor"
								stroke-width="4"
							></circle>
							<path
								class="opacity-75"
								fill="currentColor"
								d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
							></path>
						</svg>
					{/if}
					{courseCreateIssue === 'unknown' ? $t('admin.dashboard.retry') : $t('admin.courses.save')}
				</button>
			</div>
		</form>
	{:else if !$listLoad.loaded}
		<!-- ListLoadStatus above owns the unavailable state. -->
	{:else if courses.length === 0}
		<div class="card p-12 text-center">
			<svg
				class="mx-auto h-12 w-12 text-gray-400"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M12 14l9-5-9-5-9 5 9 5z"
				></path>

				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M12 14l6.16-3.422a12.083 12.083 0 01.665 6.479A11.952 11.952 0 0012 20.055a11.952 11.952 0 00-6.824-2.998 12.078 12.078 0 01.665-6.479L12 14z"
				></path>
			</svg>
			<h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">
				{$t('admin.courses.no_courses')}
			</h3>
			<button class="btn btn-primary mt-6" onclick={openNewForm}>
				{$t('admin.courses.new_course')}
			</button>
		</div>
	{:else if filteredCourses.length === 0}
		<div class="card p-8 text-center">
			<svg
				class="w-12 h-12 mx-auto text-gray-400 mb-4"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
				></path>
			</svg>
			<h3 class="text-lg font-medium text-gray-900 dark:text-white mb-2">
				{$t('admin.courses.no_results')}
			</h3>
			<button class="btn btn-secondary" onclick={() => filterStore.clearAllFilters()}>
				{$t('admin.courses.clear_filters')}
			</button>
		</div>
	{:else}
		<CourseList
			{filteredCourses}
			{selectMode}
			{selectedIds}
			{courseSavingId}
			{toggleSelect}
			{openEditForm}
			{togglePublish}
			{deleteCourse}
			{getCourseModuleCount}
			{getCourseLessonCount}
			listLocked={$listLoad.failed || $listLoad.loading}
		/>
	{/if}
</div>
