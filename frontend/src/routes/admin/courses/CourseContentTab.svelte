<script lang="ts">
	import { t } from 'svelte-i18n';
	import SingleMediaPicker from '$lib/components/admin/SingleMediaPicker.svelte';
	import AIContentHelper from '$components/admin/AIContentHelper.svelte';
	import type { Course } from './types';

	let {
		activeTab,
		editingCourse,
		title = $bindable(),
		slug = $bindable(),
		description = $bindable(),
		coverImageFile = $bindable(),
		coverImageLibraryUrl = $bindable(),
		clearCoverImage = $bindable(),
		generateSlug,
		handleFormChange
	}: {
		activeTab: string;
		editingCourse: Course | null;
		title: string;
		slug: string;
		description: string;
		coverImageFile: FileList | null;
		coverImageLibraryUrl: string;
		clearCoverImage: boolean;
		generateSlug: () => void;
		handleFormChange: () => void;
	} = $props();
</script>

<!-- Content tab -->
{#if activeTab === 'content'}
	<div class="card rounded-t-none border-t border-gray-200 dark:border-gray-700 p-6 space-y-4">
		<div>
			<label for="title" class="label">{$t('admin.courses.title')} *</label>
			<input
				type="text"
				id="title"
				bind:value={title}
				class="input"
				placeholder={$t('admin.courses.title_placeholder')}
				required
				onblur={() => !slug && generateSlug()}
			/>
		</div>

		<div>
			<label for="slug" class="label">
				{$t('admin.courses.slug')} *
				<button type="button" class="text-xs text-primary-700 ml-2" onclick={generateSlug}>
					{$t('admin.courses.generate_slug')}
				</button>
			</label>
			<input
				type="text"
				id="slug"
				bind:value={slug}
				class="input"
				placeholder={$t('admin.courses.slug_placeholder')}
				required
			/>
			<p class="text-xs text-gray-500 mt-1">
				{$t('admin.courses.slug_preview', {
					values: { slug: slug || 'course-url-slug' }
				})}
			</p>
		</div>

		<div>
			<div class="flex items-center justify-between mb-2">
				<label for="description" class="label mb-0">{$t('admin.courses.description')}</label>
				<AIContentHelper
					fieldType="course_description"
					content={description}
					context={{ title, type: 'course_description' }}
					on:apply={(e) => (description = e.detail.content)}
				/>
			</div>
			<textarea
				id="description"
				bind:value={description}
				class="input"
				rows="4"
				placeholder={$t('admin.courses.description_placeholder')}></textarea>
		</div>

		<SingleMediaPicker
			label={$t('admin.courses.cover_image')}
			helpText={$t('admin.courses.cover_image_help')}
			bind:value={coverImageLibraryUrl}
			bind:fileInput={coverImageFile}
			bind:clearExisting={clearCoverImage}
			currentFileUrl={editingCourse?.cover_image_library_url || ''}
			currentFileName={editingCourse?.cover_image || ''}
			imagesOnly={true}
			onchange={handleFormChange}
		/>
	</div>
{/if}
