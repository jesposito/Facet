<script lang="ts">
	import { t } from 'svelte-i18n';
	import type { Course, EnrollmentStats, Student } from './types';

	let {
		activeTab,
		editingCourse,
		showStudents = $bindable(),
		studentsFailed,
		loadingStudents,
		studentsCourseId,
		enrollmentStats,
		students,
		loadStudents
	}: {
		activeTab: string;
		editingCourse: Course | null;
		showStudents: boolean;
		studentsFailed: boolean;
		loadingStudents: boolean;
		studentsCourseId: string | null;
		enrollmentStats: EnrollmentStats | null;
		students: Student[];
		loadStudents: (courseId: string) => void;
	} = $props();
</script>

<!-- Students tab (enrollment dashboard) -->
{#if activeTab === 'students' && editingCourse}
	<div class="card rounded-t-none border-t border-gray-200 dark:border-gray-700 p-6 space-y-4">
		<div class="flex items-center justify-between">
			<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
				{$t('admin.courses.enrolled_students')}
			</h2>
			<button
				type="button"
				class="btn btn-secondary btn-sm"
				onclick={() => {
					showStudents = !showStudents;

					if (!showStudents) return;

					loadStudents(editingCourse!.id);
				}}
			>
				{$t('admin.courses.show_hide_enrollment')}
			</button>
		</div>

		{#if showStudents}
			{#if studentsFailed}
				<div role="alert" class="rounded-lg border border-red-300 dark:border-red-700 p-4">
					<p class="text-sm text-red-700 dark:text-red-300">
						{$t('admin.courses.failed_load_enrollment')}
					</p>
					<button
						type="button"
						class="btn btn-secondary mt-3"
						disabled={loadingStudents}
						onclick={() => loadStudents(editingCourse!.id)}
					>
						{$t('admin.dashboard.retry')}
					</button>
				</div>
			{/if}
			{#if loadingStudents}
				<div class="flex items-center justify-center py-8">
					<svg class="animate-spin h-6 w-6 text-primary-700" fill="none" viewBox="0 0 24 24">
						<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"
						></circle>
						<path
							class="opacity-75"
							fill="currentColor"
							d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
						></path>
					</svg>
				</div>
			{:else if studentsCourseId === editingCourse.id}
				<!-- Stats -->
				{#if enrollmentStats}
					<div class="grid grid-cols-2 md:grid-cols-4 gap-4">
						<div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-3 text-center">
							<div class="text-2xl font-bold text-gray-900 dark:text-white">
								{enrollmentStats.total_enrolled}
							</div>
							<div class="text-xs text-gray-500 dark:text-gray-400">
								{$t('admin.courses.stat_enrolled')}
							</div>
						</div>
						<div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-3 text-center">
							<div class="text-2xl font-bold text-green-600 dark:text-green-400">
								{enrollmentStats.completed}
							</div>
							<div class="text-xs text-gray-500 dark:text-gray-400">
								{$t('admin.courses.stat_completed')}
							</div>
						</div>
						<div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-3 text-center">
							<div class="text-2xl font-bold text-primary-700 dark:text-primary-400">
								{Math.round(enrollmentStats.average_progress)}%
							</div>
							<div class="text-xs text-gray-500 dark:text-gray-400">
								{$t('admin.courses.stat_avg_progress')}
							</div>
						</div>
						<div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-3 text-center">
							<div class="text-2xl font-bold text-purple-600 dark:text-purple-400">
								{Math.round(enrollmentStats.completion_rate)}%
							</div>
							<div class="text-xs text-gray-500 dark:text-gray-400">
								{$t('admin.courses.stat_completion_rate')}
							</div>
						</div>
					</div>
				{/if}

				<!-- Student table -->
				{#if students.length > 0}
					<div class="overflow-x-auto">
						<table class="w-full text-sm">
							<thead>
								<tr class="border-b border-gray-200 dark:border-gray-700">
									<th class="text-left py-2 px-3 font-medium text-gray-500 dark:text-gray-400">
										{$t('admin.courses.col_email')}
									</th>
									<th class="text-left py-2 px-3 font-medium text-gray-500 dark:text-gray-400">
										{$t('admin.courses.col_progress')}
									</th>
									<th class="text-left py-2 px-3 font-medium text-gray-500 dark:text-gray-400">
										{$t('admin.courses.col_lessons')}
									</th>
									<th class="text-left py-2 px-3 font-medium text-gray-500 dark:text-gray-400">
										{$t('admin.courses.col_last_active')}
									</th>
									<th class="text-left py-2 px-3 font-medium text-gray-500 dark:text-gray-400">
										{$t('admin.courses.col_certificate')}
									</th>
								</tr>
							</thead>
							<tbody>
								{#each students as student}
									<tr class="border-b border-gray-100 dark:border-gray-800">
										<td class="py-2 px-3 text-gray-900 dark:text-gray-100">{student.email}</td>
										<td class="py-2 px-3">
											<div class="flex items-center gap-2">
												<div class="w-20 bg-gray-200 dark:bg-gray-700 rounded-full h-2">
													<div
														class="h-2 rounded-full transition-all {student.progress_percent >= 100
															? 'bg-green-500'
															: 'bg-primary-600'}"
														style="width: {Math.min(student.progress_percent, 100)}%"
													></div>
												</div>
												<span class="text-xs text-gray-500 dark:text-gray-400">
													{Math.round(student.progress_percent)}%
												</span>
											</div>
										</td>
										<td class="py-2 px-3 text-gray-600 dark:text-gray-400">
											{student.lessons_completed}/{student.total_lessons}
										</td>
										<td class="py-2 px-3 text-gray-600 dark:text-gray-400">
											{#if student.last_accessed}
												{new Date(student.last_accessed).toLocaleDateString()}
											{:else}
												-
											{/if}
										</td>
										<td class="py-2 px-3">
											{#if student.has_certificate}
												<span
													class="inline-flex items-center gap-1 text-green-600 dark:text-green-400"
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
															d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
														></path>
													</svg>
													<span class="text-xs">{$t('admin.courses.cert_issued')}</span>
												</span>
											{:else}
												<span class="text-xs text-gray-400">-</span>
											{/if}
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{:else}
					<p class="text-sm text-gray-500 dark:text-gray-400 text-center py-4">
						{$t('admin.courses.no_students')}
					</p>
				{/if}
			{/if}
		{/if}
	</div>
{/if}
