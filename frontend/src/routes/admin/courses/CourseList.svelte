<script lang="ts">
	import { t } from 'svelte-i18n';
	import type { Course } from './types';

	let {
		filteredCourses,
		selectMode,
		selectedIds,
		courseSavingId,
		toggleSelect,
		openEditForm,
		togglePublish,
		deleteCourse,
		getCourseModuleCount,
		getCourseLessonCount,
		listLocked
	}: {
		filteredCourses: Course[];
		selectMode: boolean;
		selectedIds: Set<string>;
		courseSavingId: string | null;
		toggleSelect: (id: string) => void;
		openEditForm: (course: Course) => void;
		togglePublish: (course: Course) => void;
		deleteCourse: (course: Course) => void;
		getCourseModuleCount: (courseId: string) => number;
		getCourseLessonCount: (courseId: string) => number;
		listLocked: boolean;
	} = $props();
</script>

<fieldset class="contents" disabled={listLocked}>
	<!-- Course List (grid layout) -->
	<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
		{#each filteredCourses as course (course.id)}
			<div
				class="card group relative hover:shadow-lg transition-all duration-200 overflow-hidden {selectMode &&
				selectedIds.has(course.id)
					? 'ring-2 ring-primary-500'
					: ''}"
			>
				{#if selectMode}
					<div class="absolute top-3 left-3 z-10">
						<input
							type="checkbox"
							aria-label={$t('admin.bulk_actions.select_item', {
								values: { item: course.title }
							})}
							checked={selectedIds.has(course.id)}
							onchange={() => toggleSelect(course.id)}
							class="w-5 h-5 text-primary-700 rounded border-gray-300 shadow-sm"
						/>
					</div>
				{/if}

				<!-- Cover image or gradient placeholder -->
				{#if course.cover_image_library_url || course.cover_image}
					<div class="h-36 overflow-hidden bg-gray-100 dark:bg-gray-800 relative">
						<img
							src={course.cover_image_library_url || course.cover_image}
							alt={course.title}
							class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
						/>
						<div class="absolute inset-0 bg-gradient-to-t from-black/30 to-transparent"></div>
					</div>
				{:else}
					<div
						class="h-20 bg-gradient-to-br from-primary-100 to-primary-50 dark:from-primary-900 dark:to-gray-800 flex items-center justify-center"
					>
						<svg
							class="w-8 h-8 text-primary-300 dark:text-primary-700"
							fill="none"
							viewBox="0 0 24 24"
							stroke="currentColor"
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
					</div>
				{/if}

				<div class="p-4">
					<!-- Status badges -->
					<div class="flex items-center gap-1.5 mb-2 flex-wrap">
						{#if course.is_draft}
							<span
								class="px-2 py-0.5 text-xs font-medium bg-yellow-100 text-yellow-800 dark:bg-yellow-900/50 dark:text-yellow-300 rounded-full"
							>
								{$t('admin.courses.status_draft')}
							</span>
						{:else}
							<span
								class="px-2 py-0.5 text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900/50 dark:text-green-300 rounded-full"
							>
								{$t('admin.courses.status_published')}
							</span>
						{/if}
						<span
							class="px-2 py-0.5 text-xs bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400 rounded-full capitalize"
						>
							{course.visibility}
						</span>
						{#if course.access_tier === 'paid'}
							<span
								class="px-2 py-0.5 text-xs font-semibold bg-purple-100 text-purple-800 dark:bg-purple-900/50 dark:text-purple-300 rounded-full"
							>
								{$t('admin.courses.imported_paid_badge')}
							</span>
						{/if}
					</div>

					<!-- Title -->
					<h3 class="text-base font-semibold text-gray-900 dark:text-white mb-1 line-clamp-1">
						{course.title}
					</h3>

					{#if course.description}
						<p class="text-sm text-gray-500 dark:text-gray-400 mb-3 line-clamp-2">
							{course.description}
						</p>
					{/if}

					<!-- Stats row -->
					<div class="flex items-center gap-3 text-xs text-gray-500 dark:text-gray-400 mb-3">
						<span class="inline-flex items-center gap-1 capitalize">
							<svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									stroke-width="2"
									d="M13 10V3L4 14h7v7l9-11h-7z"
								></path>
							</svg>

							{course.difficulty}
						</span>
						<span class="inline-flex items-center gap-1">
							<svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									stroke-width="2"
									d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
								></path>
							</svg>

							{getCourseModuleCount(course.id)} / {getCourseLessonCount(course.id)}
						</span>
						{#if course.estimated_hours}
							<span class="inline-flex items-center gap-1">
								<svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
									></path>
								</svg>

								{course.estimated_hours}h
							</span>
						{/if}
					</div>

					<!-- Actions -->
					<div
						class="flex items-center justify-between pt-3 border-t border-gray-100 dark:border-gray-800"
					>
						<button
							class="text-sm font-medium text-primary-700 dark:text-primary-300 hover:text-primary-800 dark:hover:text-primary-200"
							onclick={() => openEditForm(course)}
							disabled={course.id === courseSavingId}
						>
							{$t('admin.courses.edit')}
						</button>
						<div class="flex items-center gap-1">
							<button
								class="btn btn-ghost btn-sm"
								title={course.is_draft
									? $t('admin.courses.publish')
									: $t('admin.courses.unpublish')}
								onclick={() => togglePublish(course)}
							>
								{#if course.is_draft}
									<svg
										class="w-4 h-4 text-green-600"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
									>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M5 13l4 4L19 7"
										></path>
									</svg>
								{:else}
									<svg
										class="w-4 h-4 text-yellow-600"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
									>
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636"
										></path>
									</svg>
								{/if}
							</button>
							<button
								class="btn btn-danger-ghost btn-sm"
								title={$t('admin.courses.delete')}
								onclick={() => deleteCourse(course)}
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
				</div>
			</div>
		{/each}
	</div>
</fieldset>
