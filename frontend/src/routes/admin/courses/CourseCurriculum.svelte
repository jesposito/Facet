<script lang="ts">
	import { t } from 'svelte-i18n';
	import DOMPurify from 'isomorphic-dompurify';
	import AIContentHelper from '$components/admin/AIContentHelper.svelte';
	import Toggle from '$components/admin/Toggle.svelte';
	import ReorderAnnouncer from '$lib/components/admin/ReorderAnnouncer.svelte';
	import type { Course } from './types';
	import type { createCurriculum } from './curriculum.svelte';
	let {
		activeTab,
		editingCourse,
		courseTitle,
		saving,
		editor
	}: {
		activeTab: string;
		editingCourse: Course | null;
		courseTitle: string;
		saving: boolean;
		editor: ReturnType<typeof createCurriculum>;
	} = $props();
</script>

<!-- Curriculum tab -->
{#if activeTab === 'curriculum'}
	<div class="card rounded-t-none border-t border-gray-200 dark:border-gray-700 p-6 space-y-4">
		<!-- Polite live region for keyboard module/lesson reorder announcements -->
		<ReorderAnnouncer bind:this={editor.form.reorderAnnouncer} />
		<div class="flex items-center justify-between">
			<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
				{$t('admin.courses.tab_curriculum')}
			</h2>
			{#if editingCourse}
				<button
					type="button"
					class="btn btn-secondary text-sm"
					disabled={!editor.form.curriculumReady}
					onclick={editor.openNewModuleForm}
				>
					+ {$t('admin.courses.add_module')}
				</button>
			{/if}
		</div>

		{#if editor.form.curriculumFailed}
			<div role="alert" class="rounded-lg border border-red-300 dark:border-red-700 p-4">
				<p class="text-sm text-red-700 dark:text-red-300">
					{$t('admin.courses.curriculum_failed')}
				</p>
				<button
					type="button"
					class="btn btn-secondary mt-3"
					disabled={editor.form.loadingCurriculum}
					onclick={editor.retryCurriculum}
				>
					{$t('admin.dashboard.retry')}
				</button>
			</div>
		{/if}

		{#if !editingCourse}
			<div class="text-center py-6 text-gray-500 dark:text-gray-400 text-sm">
				<p>{$t('admin.courses.save_first')}</p>
				<p class="text-xs mt-1">{$t('admin.courses.save_first_hint')}</p>
			</div>
		{:else if editor.form.curriculumCourseId !== editingCourse.id}
			{#if editor.form.loadingCurriculum}
				<div class="py-6 text-center">
					<div class="animate-pulse text-gray-500">
						{$t('admin.courses.loading_curriculum')}
					</div>
				</div>
			{/if}
		{:else}
			<!-- Inline Module Form -->
			{#if editor.form.showModuleForm}
				<div
					class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-4 border-2 border-primary-200 dark:border-primary-800"
				>
					{#if editor.form.moduleCreateIssue}
						<div role="alert" class="rounded-lg border border-red-300 dark:border-red-700 p-3 mb-3">
							<p class="text-sm text-red-700 dark:text-red-300">
								{$t(
									editor.form.moduleCreateIssue === 'unknown'
										? 'admin.courses.module_create_unknown'
										: 'admin.courses.module_create_differs'
								)}
							</p>
						</div>
					{/if}
					<div class="flex items-center justify-between mb-3">
						<h4 class="text-sm font-medium text-gray-900 dark:text-white">
							{editor.form.editingModule
								? $t('admin.courses.edit_module')
								: $t('admin.courses.add_module')}
						</h4>

						<button
							type="button"
							class="text-gray-500 hover:text-gray-700 dark:hover:text-gray-300"
							onclick={editor.closeModuleForm}
							aria-label={$t('admin.courses.cancel')}
						>
							<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									stroke-width="2"
									d="M6 18L18 6M6 6l12 12"
								></path>
							</svg>
						</button>
					</div>
					<div class="space-y-3">
						<div>
							<label for="module_title" class="label text-sm">
								{$t('admin.courses.module_title')}
							</label>
							<input
								type="text"
								id="module_title"
								bind:value={editor.form.moduleTitle}
								disabled={editor.form.moduleFormLocked}
								class="input"
								placeholder={$t('admin.courses.module_title_placeholder')}
							/>
						</div>
						<div>
							<div class="flex items-center justify-between mb-2">
								<label for="module_description" class="label text-sm mb-0">
									{$t('admin.courses.module_description')}
								</label>
								<AIContentHelper
									fieldType="module_description"
									content={editor.form.moduleDescription}
									context={{
										title: editor.form.moduleTitle,
										parent: courseTitle,
										type: 'module_description'
									}}
									on:apply={(e) => (editor.form.moduleDescription = e.detail.content)}
								/>
							</div>
							<textarea
								id="module_description"
								bind:value={editor.form.moduleDescription}
								disabled={editor.form.moduleFormLocked}
								class="input"
								rows="3"></textarea>
						</div>
						<!-- Module Drip Settings -->
						<div class="border-t border-gray-200 dark:border-gray-700 pt-3 mt-3 space-y-2">
							<p class="text-xs font-medium text-gray-700 dark:text-gray-300">
								{$t('admin.courses.drip_schedule')}
							</p>
							<div class="grid grid-cols-2 gap-3">
								<div>
									<label for="module_drip_days" class="label text-xs">
										{$t('admin.courses.module_drip_days')}
									</label>
									<input
										type="number"
										id="module_drip_days"
										bind:value={editor.form.moduleDripDaysAfterEnrollment}
										disabled={editor.form.moduleFormLocked}
										class="input text-sm"
										placeholder="0"
										min="0"
									/>
								</div>
								<div>
									<label for="module_drip_date" class="label text-xs">
										{$t('admin.courses.module_drip_date')}
									</label>
									<input
										type="date"
										id="module_drip_date"
										bind:value={editor.form.moduleDripUnlockDate}
										disabled={editor.form.moduleFormLocked}
										class="input text-sm"
									/>
								</div>
							</div>
							<p class="text-xs text-gray-600 dark:text-gray-400">
								{$t('admin.courses.module_drip_helper')}
							</p>
						</div>
						<div class="flex gap-2 justify-end">
							<button type="button" class="btn btn-ghost text-sm" onclick={editor.closeModuleForm}>
								{$t('admin.courses.cancel')}
							</button>
							<button
								type="button"
								class="btn btn-primary text-sm"
								onclick={editor.saveModule}
								disabled={saving || !editor.form.moduleTitle.trim() || !editor.form.curriculumReady}
							>
								{saving
									? $t('admin.courses.saving')
									: editor.form.moduleCreateIssue === 'unknown'
										? $t('admin.dashboard.retry')
										: $t('admin.courses.save_module')}
							</button>
						</div>
					</div>
				</div>
			{/if}

			{#if editor.form.courseModules.length === 0 && !editor.form.showModuleForm}
				<div class="text-center py-8 text-gray-500 dark:text-gray-400">
					<svg
						class="mx-auto h-10 w-10 text-gray-300 dark:text-gray-600 mb-3"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
						></path>
					</svg>
					<p class="text-sm">{$t('admin.courses.no_modules')}</p>
					<button
						type="button"
						class="btn btn-secondary text-sm mt-3"
						disabled={!editor.form.curriculumReady}
						onclick={editor.openNewModuleForm}
					>
						+ {$t('admin.courses.add_module')}
					</button>
				</div>
			{:else}
				<div class="space-y-4">
					{#each editor.form.courseModules as module, moduleIndex (module.id)}
						<div class="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden">
							<!-- Module Header -->
							<div class="flex items-center gap-3 px-4 py-3 bg-gray-50 dark:bg-gray-800/50">
								<button
									type="button"
									class="flex-1 text-left flex items-center gap-2"
									onclick={() => editor.toggleModuleExpand(module.id)}
								>
									<svg
										class="w-4 h-4 text-gray-400 transition-transform {editor.form.expandedModules.has(
											module.id
										)
											? 'rotate-90'
											: ''}"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
									>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M9 5l7 7-7 7"
										></path>
									</svg>
									<span class="font-medium text-gray-900 dark:text-white text-sm">
										{module.title}
									</span>
									<span class="text-xs text-gray-500">
										{editor.form.courseLessons[module.id]?.length || 0}
										{$t('admin.courses.lessons').toLowerCase()}
									</span>
									{#if module.drip_days_after_enrollment}
										<span
											class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded text-xs bg-amber-100 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400"
										>
											<svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
												<path
													stroke-linecap="round"
													stroke-linejoin="round"
													stroke-width="2"
													d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
												></path>
											</svg>

											{module.drip_days_after_enrollment}d
										</span>
									{:else if module.drip_unlock_date}
										<span
											class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded text-xs bg-amber-100 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400"
										>
											<svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
												<path
													stroke-linecap="round"
													stroke-linejoin="round"
													stroke-width="2"
													d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
												></path>
											</svg>

											drip
										</span>
									{/if}
								</button>
								<div class="flex items-center gap-1">
									<button
										type="button"
										class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30"
										onclick={() => editor.moveModule(module, 'up')}
										disabled={moduleIndex === 0 || !editor.form.curriculumReady}
										aria-label={$t('admin.courses.reorder_modules')}
									>
										<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M5 15l7-7 7 7"
											></path>
										</svg>
									</button>

									<button
										type="button"
										class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30"
										onclick={() => editor.moveModule(module, 'down')}
										disabled={moduleIndex === editor.form.courseModules.length - 1 ||
											!editor.form.curriculumReady}
										aria-label={$t('admin.courses.reorder_modules')}
									>
										<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M19 9l-7 7-7-7"
											></path>
										</svg>
									</button>

									<button
										type="button"
										class="p-1 text-gray-400 hover:text-primary-600 dark:hover:text-primary-400"
										onclick={() => editor.openEditModuleForm(module)}
										disabled={!editor.form.curriculumReady ||
											module.id === editor.form.moduleSavingId}
										aria-label={$t('admin.courses.edit_module')}
									>
										<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
											></path>
										</svg>
									</button>

									<button
										type="button"
										class="p-1 text-gray-400 hover:text-red-600 dark:hover:text-red-400"
										onclick={() => editor.deleteModule(module)}
										disabled={!editor.form.curriculumReady}
										aria-label={$t('admin.courses.delete_module')}
									>
										<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
											></path>
										</svg>
									</button>
								</div>
							</div>

							<!-- Module Content (Lessons) -->
							{#if editor.form.expandedModules.has(module.id)}
								<div class="px-4 py-3 space-y-2">
									{#if module.description}
										<p class="text-xs text-gray-500 dark:text-gray-400 mb-2">
											{module.description}
										</p>
									{/if}

									<!-- Lesson List -->
									{#each editor.form.courseLessons[module.id] || [] as lesson, lessonIndex (lesson.id)}
										<div class="border border-gray-100 dark:border-gray-700 rounded-lg">
											<!-- Lesson Header -->
											<div class="flex items-center gap-3 px-3 py-2">
												<button
													type="button"
													class="flex-1 text-left flex items-center gap-2"
													onclick={() => editor.toggleLessonExpand(lesson.id)}
												>
													<svg
														class="w-3 h-3 text-gray-400 transition-transform {editor.form.expandedLessons.has(
															lesson.id
														)
															? 'rotate-90'
															: ''}"
														fill="none"
														viewBox="0 0 24 24"
														stroke="currentColor"
													>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															stroke-width="2"
															d="M9 5l7 7-7 7"
														></path>
													</svg>
													<span class="text-sm text-gray-900 dark:text-white">{lesson.title}</span>
													<span
														class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded text-xs font-medium
																{lesson.content_type === 'video'
															? 'bg-sky-100 dark:bg-sky-900/30 text-sky-700 dark:text-sky-400'
															: lesson.content_type === 'text'
																? 'bg-amber-100 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400'
																: lesson.content_type === 'quiz'
																	? 'bg-violet-100 dark:bg-violet-900/30 text-violet-700 dark:text-violet-400'
																	: 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-400'}"
													>
														{$t('admin.courses.lesson_type_' + lesson.content_type)}
													</span>
													{#if lesson.estimated_minutes}
														<span class="text-xs text-gray-500">{lesson.estimated_minutes}m</span>
													{/if}
													{#if lesson.is_preview}
														<span class="text-xs text-primary-700 dark:text-primary-400">
															{$t('admin.courses.preview_badge')}
														</span>
													{/if}
												</button>
												<div class="flex items-center gap-1">
													<button
														type="button"
														class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30"
														onclick={() => editor.moveLesson(lesson, module.id, 'up')}
														disabled={lessonIndex === 0 || !editor.form.curriculumReady}
														aria-label={$t('admin.courses.reorder_lessons')}
													>
														<svg
															class="w-3 h-3"
															fill="none"
															viewBox="0 0 24 24"
															stroke="currentColor"
														>
															<path
																stroke-linecap="round"
																stroke-linejoin="round"
																stroke-width="2"
																d="M5 15l7-7 7 7"
															></path>
														</svg>
													</button>

													<button
														type="button"
														class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30"
														onclick={() => editor.moveLesson(lesson, module.id, 'down')}
														disabled={lessonIndex ===
															(editor.form.courseLessons[module.id]?.length || 0) - 1 ||
															!editor.form.curriculumReady}
														aria-label={$t('admin.courses.reorder_lessons')}
													>
														<svg
															class="w-3 h-3"
															fill="none"
															viewBox="0 0 24 24"
															stroke="currentColor"
														>
															<path
																stroke-linecap="round"
																stroke-linejoin="round"
																stroke-width="2"
																d="M19 9l-7 7-7-7"
															></path>
														</svg>
													</button>

													<button
														type="button"
														class="p-1 text-gray-400 hover:text-primary-600 dark:hover:text-primary-400 disabled:opacity-30"
														onclick={() => editor.openEditLessonForm(lesson, module.id)}
														disabled={!editor.form.curriculumReady ||
															lesson.id === editor.form.lessonSavingId}
														aria-label={$t('admin.courses.edit_lesson')}
													>
														<svg
															class="w-3 h-3"
															fill="none"
															viewBox="0 0 24 24"
															stroke="currentColor"
														>
															<path
																stroke-linecap="round"
																stroke-linejoin="round"
																stroke-width="2"
																d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
															></path>
														</svg>
													</button>

													<button
														type="button"
														class="p-1 text-gray-400 hover:text-red-600 dark:hover:text-red-400"
														onclick={() => editor.deleteLesson(lesson)}
														disabled={!editor.form.curriculumReady}
														aria-label={$t('admin.courses.delete_lesson')}
													>
														<svg
															class="w-3 h-3"
															fill="none"
															viewBox="0 0 24 24"
															stroke="currentColor"
														>
															<path
																stroke-linecap="round"
																stroke-linejoin="round"
																stroke-width="2"
																d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
															></path>
														</svg>
													</button>
												</div>
											</div>

											<!-- Lesson Content (expanded inline) -->
											{#if editor.form.expandedLessons.has(lesson.id)}
												<div
													class="px-3 pb-3 pt-1 border-t border-gray-100 dark:border-gray-700 space-y-3"
												>
													{#if lesson.video_url}
														<div>
															<span class="label text-xs">
																{$t('admin.courses.lesson_video_url')}
															</span>
															<p class="text-sm text-gray-600 dark:text-gray-400 break-all">
																{lesson.video_url}
															</p>
														</div>
													{/if}
													{#if lesson.content}
														<div>
															<span class="label text-xs">
																{$t('admin.courses.lesson_content')}
															</span>
															<div
																class="text-sm text-gray-600 dark:text-gray-400 bg-gray-50 dark:bg-gray-900/30 rounded p-2 max-h-32 overflow-y-auto font-mono text-xs whitespace-pre-wrap"
															>
																{lesson.content}
															</div>
														</div>
													{/if}
													{#if !lesson.video_url && !lesson.content}
														<p class="text-xs text-gray-400 italic">
															{$t('admin.courses.no_content_yet')}
														</p>
													{/if}
												</div>
											{/if}
										</div>
									{/each}

									<!-- New Lesson Form (inline) -->
									{#if editor.form.showLessonForm === module.id}
										<div
											class="bg-primary-50/50 dark:bg-primary-900/10 rounded-lg p-3 border border-primary-200 dark:border-primary-800 space-y-3"
										>
											<div class="flex items-center justify-between">
												<h5 class="text-sm font-medium text-gray-900 dark:text-white">
													{editor.form.editingLesson
														? $t('admin.courses.edit_lesson')
														: $t('admin.courses.add_lesson')}
												</h5>

												<button
													type="button"
													class="text-gray-500 hover:text-gray-700 dark:hover:text-gray-300"
													onclick={editor.closeLessonForm}
													aria-label={$t('admin.courses.cancel')}
												>
													<svg
														class="w-4 h-4"
														fill="none"
														viewBox="0 0 24 24"
														stroke="currentColor"
													>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															stroke-width="2"
															d="M6 18L18 6M6 6l12 12"
														></path>
													</svg>
												</button>
											</div>
											<fieldset class="min-w-0 space-y-3" disabled={editor.form.lessonFormLocked}>
												<div>
													<label for="lesson_title" class="label text-xs">
														{$t('admin.courses.lesson_title')} *
													</label>
													<input
														type="text"
														id="lesson_title"
														bind:value={editor.form.lessonTitle}
														class="input text-sm"
														placeholder={$t('admin.courses.lesson_title_placeholder')}
													/>
												</div>
												<div class="grid grid-cols-2 gap-3">
													<div>
														<label for="lesson_content_type" class="label text-xs">
															{$t('admin.courses.lesson_content_type')}
														</label>
														<select
															id="lesson_content_type"
															bind:value={editor.form.lessonContentType}
															class="input text-sm"
														>
															<option value="video">{$t('admin.courses.lesson_type_video')}</option>
															<option value="text">{$t('admin.courses.lesson_type_text')}</option>
															<option value="mixed">{$t('admin.courses.lesson_type_mixed')}</option>
															<option value="quiz">{$t('admin.courses.lesson_type_quiz')}</option>
														</select>
													</div>
													<div>
														<label for="lesson_minutes" class="label text-xs">
															{$t('admin.courses.lesson_estimated_minutes')}
														</label>
														<input
															type="number"
															id="lesson_minutes"
															bind:value={editor.form.lessonEstimatedMinutes}
															class="input text-sm"
															min="0"
														/>
													</div>
												</div>
												{#if editor.form.lessonContentType === 'video' || editor.form.lessonContentType === 'mixed'}
													<div>
														<label for="lesson_video_url" class="label text-xs">
															{$t('admin.courses.lesson_video_url')}
														</label>
														<input
															type="url"
															id="lesson_video_url"
															bind:value={editor.form.lessonVideoUrl}
															class="input text-sm"
															placeholder={$t('admin.courses.lesson_video_url_placeholder')}
														/>
														{#if editor.form.lessonVideoUrl && !editor.form.lessonVideoUrl.match(/(?:youtube\.com\/watch\?v=|youtu\.be\/|vimeo\.com\/\d+)/)}
															<p class="text-xs text-amber-600 dark:text-amber-400 mt-1">
																{$t('admin.courses.video_url_warning')}
															</p>
														{/if}
													</div>
												{/if}
												{#if editor.form.lessonContentType === 'text' || editor.form.lessonContentType === 'mixed'}
													<div>
														<div class="flex items-center justify-between mb-1">
															<label for="lesson_content" class="label text-xs">
																{$t('admin.courses.lesson_content')} (Markdown)
															</label>
															<button
																type="button"
																class="text-xs text-primary-700 dark:text-primary-400 hover:underline"
																onclick={() =>
																	(editor.form.lessonPreviewMode = !editor.form.lessonPreviewMode)}
															>
																{editor.form.lessonPreviewMode
																	? $t('admin.courses.edit_mode')
																	: $t('admin.courses.preview_mode')}
															</button>
														</div>
														{#if editor.form.lessonPreviewMode}
															<div
																class="prose dark:prose-invert max-w-none text-sm bg-white dark:bg-gray-800 rounded-lg p-4 border border-gray-200 dark:border-gray-700 min-h-[150px]"
															>
																{#if editor.form.lessonContent.trim()}
																	{@html DOMPurify.sanitize(editor.form.lessonContent)}
																{:else}
																	<p class="text-gray-400 italic">
																		{$t('admin.courses.no_content_preview')}
																	</p>
																{/if}
															</div>
														{:else}
															<div class="flex justify-end mb-2">
																<AIContentHelper
																	fieldType="lesson_content"
																	content={editor.form.lessonContent}
																	context={{
																		title: editor.form.lessonTitle,
																		parent: editor.form.moduleTitle,
																		type: 'lesson_content'
																	}}
																	on:apply={(e) => (editor.form.lessonContent = e.detail.content)}
																/>
															</div>
															<textarea
																id="lesson_content"
																bind:value={editor.form.lessonContent}
																class="input text-sm"
																rows="8"
																placeholder={$t('admin.courses.description_placeholder')}
															></textarea>
														{/if}
													</div>
												{/if}
												{#if editor.form.lessonContentType === 'quiz'}
													<!-- Quiz Builder -->
													<div
														class="space-y-4 border border-gray-200 dark:border-gray-700 rounded-lg p-4 bg-gray-50 dark:bg-gray-800/50"
													>
														{#if editor.form.quizFailed}
															<div
																role="alert"
																class="rounded-lg border border-red-300 dark:border-red-700 p-3"
															>
																<p class="text-sm text-red-700 dark:text-red-300">
																	{$t('admin.courses.quiz_read_failed')}
																</p>
																<button
																	type="button"
																	class="btn btn-secondary mt-2 text-sm"
																	disabled={editor.form.loadingQuiz}
																	onclick={editor.retryQuiz}
																>
																	{$t('admin.dashboard.retry')}
																</button>
															</div>
														{/if}
														{#if editor.form.quizSaveIssue}
															<div
																role="alert"
																class="rounded-lg border border-red-300 dark:border-red-700 p-3"
															>
																<p class="text-sm text-red-700 dark:text-red-300">
																	{$t(
																		editor.form.quizSaveIssue === 'conflict'
																			? 'admin.courses.quiz_save_conflict'
																			: 'admin.courses.quiz_save_partial'
																	)}
																</p>
															</div>
														{/if}
														{#if editor.form.loadingQuiz && !editor.form.quizEditable}
															<div class="flex items-center justify-center py-6">
																<svg
																	class="animate-spin h-5 w-5 text-primary-700"
																	fill="none"
																	viewBox="0 0 24 24"
																>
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
															</div>
														{:else if editor.form.quizEditable}
															<h4
																class="text-sm font-semibold text-gray-900 dark:text-white flex items-center gap-2"
															>
																<svg
																	class="w-4 h-4"
																	fill="none"
																	viewBox="0 0 24 24"
																	stroke="currentColor"
																>
																	<path
																		stroke-linecap="round"
																		stroke-linejoin="round"
																		stroke-width="2"
																		d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4"
																	></path>
																</svg>
																{$t('admin.courses.quiz_title')}
															</h4>
															<div>
																<label for="quiz_title" class="label text-xs">
																	{$t('admin.courses.quiz_title')}
																</label>
																<input
																	type="text"
																	id="quiz_title"
																	bind:value={editor.form.quizTitle}
																	class="input text-sm"
																	placeholder={editor.form.lessonTitle || 'Quiz title...'}
																/>
															</div>
															<div class="grid grid-cols-3 gap-3">
																<div>
																	<label for="quiz_passing_score" class="label text-xs">
																		{$t('admin.courses.quiz_passing_score')}
																	</label>
																	<div class="flex items-center gap-1">
																		<input
																			type="number"
																			id="quiz_passing_score"
																			bind:value={editor.form.quizPassingScore}
																			class="input text-sm"
																			min="0"
																			max="100"
																		/>
																		<span class="text-xs text-gray-500">%</span>
																	</div>
																</div>
																<div>
																	<label for="quiz_max_attempts" class="label text-xs">
																		{$t('admin.courses.quiz_max_attempts')}
																	</label>
																	<input
																		type="number"
																		id="quiz_max_attempts"
																		bind:value={editor.form.quizMaxAttempts}
																		class="input text-sm"
																		min="0"
																	/>
																</div>
																<div class="flex items-end pb-1">
																	<Toggle
																		bind:checked={editor.form.quizRandomize}
																		id="quiz_randomize"
																		label={$t('admin.courses.quiz_randomize')}
																	/>
																</div>
															</div>

															<!-- Questions List -->
															<div class="space-y-3">
																{#each editor.form.quizQuestions as question, qIndex}
																	<div
																		class="border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-800 p-3 space-y-3"
																	>
																		<div class="flex items-center justify-between">
																			<span
																				class="text-xs font-medium text-gray-500 dark:text-gray-400"
																			>
																				{$t('admin.courses.quiz_question_text')}
																				{qIndex + 1}
																			</span>
																			<div class="flex items-center gap-1">
																				<button
																					type="button"
																					class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30"
																					disabled={qIndex === 0}
																					onclick={() => editor.moveQuizQuestion(qIndex, -1)}
																					title={$t('admin.courses.reorder_modules')}
																				>
																					<svg
																						class="w-3.5 h-3.5"
																						fill="none"
																						viewBox="0 0 24 24"
																						stroke="currentColor"
																					>
																						<path
																							stroke-linecap="round"
																							stroke-linejoin="round"
																							stroke-width="2"
																							d="M5 15l7-7 7 7"
																						></path>
																					</svg>
																				</button>

																				<button
																					type="button"
																					class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30"
																					disabled={qIndex === editor.form.quizQuestions.length - 1}
																					onclick={() => editor.moveQuizQuestion(qIndex, 1)}
																					title={$t('admin.courses.reorder_modules')}
																				>
																					<svg
																						class="w-3.5 h-3.5"
																						fill="none"
																						viewBox="0 0 24 24"
																						stroke="currentColor"
																					>
																						<path
																							stroke-linecap="round"
																							stroke-linejoin="round"
																							stroke-width="2"
																							d="M19 9l-7 7-7-7"
																						></path>
																					</svg>
																				</button>

																				<button
																					type="button"
																					class="p-1 text-red-400 hover:text-red-600"
																					onclick={() => editor.removeQuizQuestion(qIndex)}
																					title={$t('admin.courses.delete')}
																				>
																					<svg
																						class="w-3.5 h-3.5"
																						fill="none"
																						viewBox="0 0 24 24"
																						stroke="currentColor"
																					>
																						<path
																							stroke-linecap="round"
																							stroke-linejoin="round"
																							stroke-width="2"
																							d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
																						></path>
																					</svg>
																				</button>
																			</div>
																		</div>

																		<div class="grid grid-cols-2 gap-3">
																			<label class="block">
																				<span class="label text-xs">
																					{$t('admin.courses.quiz_question_type')}
																				</span>
																				<select
																					class="input text-sm"
																					value={question.question_type}
																					onchange={(e) =>
																						editor.setQuestionType(
																							qIndex,
																							(e.target as HTMLSelectElement).value as
																								'multiple_choice' | 'true_false'
																						)}
																				>
																					<option value="multiple_choice">
																						{$t('admin.courses.quiz_multiple_choice')}
																					</option>
																					<option value="true_false">
																						{$t('admin.courses.quiz_true_false')}
																					</option>
																				</select>
																			</label>
																			<label class="block">
																				<span class="label text-xs">
																					{$t('admin.courses.quiz_points')}
																				</span>
																				<input
																					type="number"
																					bind:value={question.points}
																					class="input text-sm"
																					min="0"
																				/>
																			</label>
																		</div>

																		<div>
																			<label for="quiz-question-{qIndex}" class="label text-xs">
																				{$t('admin.courses.quiz_question_text')}
																			</label>
																			<textarea
																				id="quiz-question-{qIndex}"
																				bind:value={question.question_text}
																				class="input text-sm"
																				rows="2"
																				placeholder={$t('admin.courses.quiz_question_text')}
																			></textarea>
																		</div>

																		<!-- Options -->
																		<div class="space-y-2">
																			<span
																				class="text-xs font-medium text-gray-500 dark:text-gray-400"
																			>
																				{$t('admin.courses.quiz_correct_answer')}
																			</span>
																			{#each question.options as option, oIndex}
																				<div class="flex items-center gap-2">
																					<input
																						type="radio"
																						name="correct_{qIndex}"
																						checked={option.is_correct}
																						onchange={() => editor.setCorrectOption(qIndex, oIndex)}
																						class="text-primary-700 focus:ring-primary-500"
																					/>
																					{#if question.question_type === 'true_false'}
																						<span class="text-sm text-gray-700 dark:text-gray-300">
																							{option.text}
																						</span>
																					{:else}
																						<input
																							type="text"
																							bind:value={option.text}
																							class="input text-sm flex-1"
																							placeholder="Option {oIndex + 1}"
																						/>
																						{#if question.options.length > 2}
																							<button
																								type="button"
																								class="p-1 text-gray-400 hover:text-red-500"
																								onclick={() =>
																									editor.removeQuizOption(qIndex, oIndex)}
																								title={$t('admin.courses.delete')}
																							>
																								<svg
																									class="w-3.5 h-3.5"
																									fill="none"
																									viewBox="0 0 24 24"
																									stroke="currentColor"
																								>
																									<path
																										stroke-linecap="round"
																										stroke-linejoin="round"
																										stroke-width="2"
																										d="M6 18L18 6M6 6l12 12"
																									></path>
																								</svg>
																							</button>
																						{/if}
																					{/if}
																				</div>
																			{/each}
																			{#if question.question_type === 'multiple_choice' && question.options.length < 6}
																				<button
																					type="button"
																					class="text-xs text-primary-700 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300"
																					onclick={() => editor.addQuizOption(qIndex)}
																				>
																					+ {$t('admin.courses.quiz_add_option')}
																				</button>
																			{/if}
																		</div>

																		<label class="block">
																			<span class="label text-xs">
																				{$t('admin.courses.quiz_explanation')}
																			</span>
																			<textarea
																				bind:value={question.explanation}
																				class="input text-sm"
																				rows="2"
																				placeholder={$t('admin.courses.quiz_explanation')}
																			></textarea>
																		</label>
																	</div>
																{/each}
															</div>

															<button
																type="button"
																class="w-full text-left text-sm text-primary-700 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300 py-2 px-3 rounded hover:bg-primary-50 dark:hover:bg-primary-900/10 transition-colors border border-dashed border-gray-300 dark:border-gray-600"
																onclick={editor.addQuizQuestion}
															>
																+ {$t('admin.courses.quiz_add_question')}
															</button>
														{/if}
													</div>
												{/if}
												<Toggle
													bind:checked={editor.form.lessonIsPreview}
													id="lesson_is_preview"
													label={$t('admin.courses.lesson_is_preview')}
												/>
												<!-- Attachments -->
												<div>
													<label for="lesson_attachments" class="label text-xs">
														{$t('admin.courses.attachments_label')}
													</label>
													<input
														type="file"
														id="lesson_attachments"
														bind:this={editor.form.lessonFileInput}
														multiple
														accept=".pdf,.pptx,.ppt,.zip,.tar.gz,.doc,.docx,.xls,.xlsx,.txt,.md,.csv"
														onchange={(e) => {
															editor.form.lessonAttachmentFiles = (
																e.target as HTMLInputElement
															).files;
														}}
														class="block w-full text-sm text-gray-500 dark:text-gray-400
																file:mr-4 file:py-2 file:px-4
																file:rounded-md file:border-0
																file:text-sm file:font-medium
																file:bg-primary-50 file:text-primary-700
																dark:file:bg-primary-900/20 dark:file:text-primary-400
																hover:file:bg-primary-100 dark:hover:file:bg-primary-900/30
																file:cursor-pointer"
													/>
													{#if editor.form.editingLesson?.lesson?.id}
														{@const existingAttachments =
															editor.form.editingLesson.lesson.attachments || []}
														{#if existingAttachments.length > 0}
															<div class="mt-2 space-y-1">
																<span class="text-xs text-gray-500 dark:text-gray-400">
																	{$t('admin.courses.attachments_label')}:
																</span>
																{#each existingAttachments as attachment}
																	<div
																		class="flex items-center gap-2 text-xs text-gray-600 dark:text-gray-400"
																	>
																		<svg
																			class="w-3.5 h-3.5"
																			fill="none"
																			viewBox="0 0 24 24"
																			stroke="currentColor"
																		>
																			<path
																				stroke-linecap="round"
																				stroke-linejoin="round"
																				stroke-width="2"
																				d="M15.172 7l-6.586 6.586a2 2 0 102.828 2.828l6.414-6.586a4 4 0 00-5.656-5.656l-6.415 6.585a6 6 0 108.486 8.486L20.5 13"
																			></path>
																		</svg>
																		<span>{attachment}</span>
																	</div>
																{/each}
															</div>
														{/if}
													{/if}
												</div>
											</fieldset>
											{#if editor.form.lessonCreateIssue}
												<div
													role="alert"
													class="rounded-lg border border-red-300 dark:border-red-700 p-3"
												>
													<p class="text-sm text-red-700 dark:text-red-300">
														{$t(
															editor.form.lessonCreateIssue === 'unknown'
																? 'admin.courses.lesson_create_unknown'
																: 'admin.courses.lesson_create_differs'
														)}
													</p>
													{#if editor.form.lessonCreateIssue === 'unknown'}
														<button
															type="button"
															class="btn btn-secondary mt-2 text-sm"
															disabled={saving}
															onclick={editor.saveLesson}
														>
															{$t('admin.dashboard.retry')}
														</button>
													{/if}
												</div>
											{/if}
											<div class="flex gap-2 justify-end">
												<button
													type="button"
													class="btn btn-ghost text-sm"
													onclick={editor.closeLessonForm}
												>
													{$t('admin.courses.cancel')}
												</button>
												<button
													type="button"
													class="btn btn-primary text-sm"
													onclick={editor.saveLesson}
													disabled={saving ||
														!editor.form.lessonTitle.trim() ||
														!editor.form.curriculumReady ||
														editor.form.lessonCreateIssue === 'unknown' ||
														(editor.form.lessonContentType === 'quiz' && !editor.form.quizReady)}
												>
													{saving ? $t('admin.courses.saving') : $t('admin.courses.save_lesson')}
												</button>
											</div>
										</div>
									{:else}
										<button
											type="button"
											class="w-full text-left text-sm text-primary-700 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300 py-2 px-3 rounded hover:bg-primary-50 dark:hover:bg-primary-900/10 transition-colors"
											onclick={() => editor.openNewLessonForm(module.id)}
										>
											+ {$t('admin.courses.add_lesson')}
										</button>
									{/if}
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		{/if}
	</div>
{/if}
