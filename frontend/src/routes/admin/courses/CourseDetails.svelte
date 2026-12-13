<script lang="ts">
	import { t } from 'svelte-i18n';
	import AIContentHelper from '$components/admin/AIContentHelper.svelte';
	import type { Course } from './types';

	let {
		activeTab,
		difficulty = $bindable(),
		estimatedHours = $bindable(),
		instructorName = $bindable(),
		instructorBio = $bindable(),
		tags = $bindable(),
		tagInput = $bindable(),
		learningOutcomes = $bindable(),
		outcomeInput = $bindable(),
		removeTag,
		handleTagKeydown,
		addTag,
		removeOutcome,
		handleOutcomeKeydown,
		addOutcome
	}: {
		activeTab: string;
		difficulty: Course['difficulty'];
		estimatedHours: number;
		instructorName: string;
		instructorBio: string;
		tags: string[];
		tagInput: string;
		learningOutcomes: string[];
		outcomeInput: string;
		removeTag: (tag: string) => void;
		handleTagKeydown: (event: KeyboardEvent) => void;
		addTag: () => void;
		removeOutcome: (outcome: string) => void;
		handleOutcomeKeydown: (event: KeyboardEvent) => void;
		addOutcome: () => void;
	} = $props();
</script>

<!-- Details tab -->
{#if activeTab === 'details'}
	<div class="card rounded-t-none border-t border-gray-200 dark:border-gray-700 p-6 space-y-4">
		<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
			{$t('admin.courses.section_details')}
		</h2>

		<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
			<div>
				<label for="difficulty" class="label">{$t('admin.courses.difficulty')}</label>
				<select id="difficulty" bind:value={difficulty} class="input">
					<option value="beginner">{$t('admin.courses.difficulty_beginner')}</option>
					<option value="intermediate">{$t('admin.courses.difficulty_intermediate')}</option>
					<option value="advanced">{$t('admin.courses.difficulty_advanced')}</option>
				</select>
			</div>
			<div>
				<label for="estimated_hours" class="label">{$t('admin.courses.estimated_hours')}</label>
				<input
					type="number"
					id="estimated_hours"
					bind:value={estimatedHours}
					class="input"
					min="0"
				/>
			</div>
			<div>
				<label for="instructor_name" class="label">{$t('admin.courses.instructor_name')}</label>
				<input
					type="text"
					id="instructor_name"
					bind:value={instructorName}
					class="input"
					placeholder={$t('admin.courses.instructor_name_placeholder')}
				/>
			</div>
		</div>

		<div>
			<div class="flex items-center justify-between mb-2">
				<label for="instructor_bio" class="label mb-0">{$t('admin.courses.instructor_bio')}</label>
				<AIContentHelper
					fieldType="instructor_bio"
					content={instructorBio}
					context={{ title: instructorName, type: 'instructor_bio' }}
					on:apply={(e) => (instructorBio = e.detail.content)}
				/>
			</div>
			<textarea id="instructor_bio" bind:value={instructorBio} class="input" rows="3"></textarea>
		</div>

		<div>
			<span class="label">{$t('admin.courses.tags')}</span>
			<div class="flex flex-wrap gap-2 mb-2">
				{#each tags as tag}
					<span
						class="inline-flex items-center gap-1 px-2 py-1 bg-gray-100 dark:bg-gray-700 rounded text-sm"
					>
						{tag}

						<button
							type="button"
							class="text-gray-500 hover:text-red-500"
							onclick={() => removeTag(tag)}
							aria-label={$t('admin.courses.delete')}
						>
							<svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									stroke-width="2"
									d="M6 18L18 6M6 6l12 12"
								></path>
							</svg>
						</button>
					</span>
				{/each}
			</div>
			<div class="flex gap-2">
				<input
					type="text"
					bind:value={tagInput}
					class="input flex-1"
					placeholder={$t('admin.courses.tag_placeholder')}
					onkeydown={handleTagKeydown}
				/>
				<button type="button" class="btn btn-secondary" onclick={addTag}
					>{$t('admin.courses.add_tag')}</button
				>
			</div>
		</div>

		<div>
			<span class="label">{$t('admin.courses.learning_outcomes')}</span>
			<div class="space-y-1 mb-2">
				{#each learningOutcomes as outcome}
					<div class="flex items-center gap-2">
						<span class="flex-1 text-sm text-gray-700 dark:text-gray-300">{outcome}</span>

						<button
							type="button"
							onclick={() => removeOutcome(outcome)}
							class="text-red-600 hover:text-red-700 dark:text-red-400"
							aria-label={$t('admin.courses.delete')}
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
				{/each}
			</div>
			<div class="flex gap-2">
				<input
					type="text"
					bind:value={outcomeInput}
					class="input flex-1"
					placeholder={$t('admin.courses.learning_outcomes_placeholder')}
					onkeydown={handleOutcomeKeydown}
				/>
				<button type="button" class="btn btn-secondary" onclick={addOutcome}
					>{$t('admin.courses.add_outcome')}</button
				>
			</div>
		</div>
	</div>
{/if}
