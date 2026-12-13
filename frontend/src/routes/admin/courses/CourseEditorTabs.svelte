<script lang="ts">
	import { t } from 'svelte-i18n';
	import type { Course } from './types';

	let {
		activeTab = $bindable(),
		editingCourse,
		curriculumCourseId,
		moduleCount,
		closeForm
	}: {
		activeTab: 'content' | 'curriculum' | 'settings' | 'details' | 'students';
		editingCourse: Course | null;
		curriculumCourseId: string | null;
		moduleCount: number;
		closeForm: () => void;
	} = $props();
</script>

<!-- Editor header + tab navigation -->
<div class="card rounded-b-none border-b-0">
	<div class="flex items-center justify-between px-6 pt-5 pb-4">
		<div>
			<h2 class="text-xl font-bold text-gray-900 dark:text-white">
				{editingCourse ? $t('admin.courses.edit_course') : $t('admin.courses.new_course')}
			</h2>
			{#if editingCourse}
				<p class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">/{editingCourse.slug}</p>
			{/if}
		</div>

		<button
			type="button"
			class="p-2 rounded-lg text-gray-400 hover:text-gray-600 hover:bg-gray-100 dark:hover:text-gray-300 dark:hover:bg-gray-800 transition-colors"
			onclick={closeForm}
			aria-label={$t('admin.courses.cancel')}
		>
			<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M6 18L18 6M6 6l12 12"
				></path>
			</svg>
		</button>
	</div>
	<nav class="flex gap-0 px-6 -mb-px" aria-label={$t('admin.courses.tab_content')}>
		<button
			type="button"
			onclick={() => (activeTab = 'content')}
			class="px-4 py-2.5 text-sm font-medium border-b-2 transition-colors
							{activeTab === 'content'
				? 'border-primary-600 text-primary-700 dark:text-primary-400 dark:border-primary-400'
				: 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300 dark:hover:border-gray-600'}"
		>
			<span class="flex items-center gap-1.5">
				<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
					></path>
				</svg>

				{$t('admin.courses.tab_content')}
			</span>
		</button>
		<button
			type="button"
			onclick={() => (activeTab = 'curriculum')}
			class="px-4 py-2.5 text-sm font-medium border-b-2 transition-colors
							{activeTab === 'curriculum'
				? 'border-primary-600 text-primary-700 dark:text-primary-400 dark:border-primary-400'
				: 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300 dark:hover:border-gray-600'}"
		>
			<span class="flex items-center gap-1.5">
				<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
					></path>
				</svg>

				{$t('admin.courses.tab_curriculum')}
				{#if editingCourse && curriculumCourseId === editingCourse.id}
					<span
						class="ml-1 text-xs px-1.5 py-0.5 rounded-full bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400"
					>
						{moduleCount}
					</span>
				{/if}
			</span>
		</button>
		<button
			type="button"
			onclick={() => (activeTab = 'settings')}
			class="px-4 py-2.5 text-sm font-medium border-b-2 transition-colors
							{activeTab === 'settings'
				? 'border-primary-600 text-primary-700 dark:text-primary-400 dark:border-primary-400'
				: 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300 dark:hover:border-gray-600'}"
		>
			<span class="flex items-center gap-1.5">
				<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"
					></path>

					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
					></path>
				</svg>

				{$t('admin.courses.tab_settings')}
			</span>
		</button>
		<button
			type="button"
			onclick={() => (activeTab = 'details')}
			class="px-4 py-2.5 text-sm font-medium border-b-2 transition-colors
							{activeTab === 'details'
				? 'border-primary-600 text-primary-700 dark:text-primary-400 dark:border-primary-400'
				: 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300 dark:hover:border-gray-600'}"
		>
			<span class="flex items-center gap-1.5">
				<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"
					></path>
				</svg>

				{$t('admin.courses.section_details')}
			</span>
		</button>
		{#if editingCourse}
			<button
				type="button"
				onclick={() => (activeTab = 'students')}
				class="px-4 py-2.5 text-sm font-medium border-b-2 transition-colors
								{activeTab === 'students'
					? 'border-primary-600 text-primary-700 dark:text-primary-400 dark:border-primary-400'
					: 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300 dark:hover:border-gray-600'}"
			>
				<span class="flex items-center gap-1.5">
					<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z"
						></path>
					</svg>

					{$t('admin.courses.enrolled_students')}
				</span>
			</button>
		{/if}
	</nav>
</div>
