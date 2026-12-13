<script lang="ts">
	import { t } from 'svelte-i18n';
	import Toggle from '$components/admin/Toggle.svelte';
	import VisibilitySelector from '$components/admin/VisibilitySelector.svelte';
	import type { Course } from './types';

	let {
		activeTab,
		accessTier,
		visibility = $bindable(),
		isDraft = $bindable(),
		sequentialAccess = $bindable(),
		enableProgress = $bindable(),
		showProgressBar = $bindable(),
		requireEnrollment = $bindable(),
		enableCertificates = $bindable()
	}: {
		activeTab: string;
		accessTier: Course['access_tier'];
		visibility: Course['visibility'];
		isDraft: boolean;
		sequentialAccess: boolean;
		enableProgress: boolean;
		showProgressBar: boolean;
		requireEnrollment: boolean;
		enableCertificates: boolean;
	} = $props();
</script>

<!-- Settings tab -->
{#if activeTab === 'settings'}
	<div class="card rounded-t-none border-t border-gray-200 dark:border-gray-700 p-6 space-y-4">
		<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
			{$t('admin.courses.section_publishing')}
		</h2>

		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			<VisibilitySelector bind:value={visibility} />
		</div>

		<!-- Course sales are Facet Cloud-only, so there is no price or
						     paid-tier control here. An imported paid course keeps its
						     tier and price untouched; the server refuses any change. -->
		{#if accessTier === 'paid'}
			<p
				class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-800 dark:bg-amber-900/20 dark:text-amber-200"
				data-testid="course-sales-unavailable-admin"
			>
				{$t('admin.courses.sales_unavailable_imported')}
			</p>
		{:else}
			<p class="text-sm text-gray-500 dark:text-gray-400" data-testid="course-free-note">
				{$t('admin.courses.sales_cloud_only')}
			</p>
		{/if}

		<div class="flex items-center gap-6">
			<Toggle bind:checked={isDraft} id="is_draft" label={$t('admin.courses.is_draft')} />
			<Toggle
				bind:checked={sequentialAccess}
				id="sequential_access"
				label={$t('admin.courses.sequential_access')}
			/>
		</div>
		<div class="flex items-center gap-6">
			<Toggle
				bind:checked={enableProgress}
				id="enable_progress"
				label={$t('admin.courses.track_progress')}
			/>
			<Toggle
				bind:checked={showProgressBar}
				id="show_progress_bar"
				label={$t('admin.courses.show_progress_bar')}
				disabled={!enableProgress}
			/>
			<Toggle
				bind:checked={requireEnrollment}
				id="require_enrollment"
				label={$t('admin.courses.require_enrollment')}
			/>
			<Toggle
				bind:checked={enableCertificates}
				id="enable_certificates"
				label={$t('admin.courses.issue_certificates')}
				disabled={!enableProgress}
			/>
		</div>
		<p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
			{$t('admin.courses.enrollment_help')}
		</p>
		<p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
			{$t('admin.courses.certificates_help')}
		</p>
	</div>
{/if}
