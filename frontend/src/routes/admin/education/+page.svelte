<script lang="ts">
	import { preventDefault } from 'svelte/legacy';

	import { onMount } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { pb, type Education } from '$lib/pocketbase';
	import { t } from 'svelte-i18n';
	import { brandName } from '$lib/stores/plan';
	import { collection, getCollectionName } from '$lib/stores/demo';
	import { readAllRecords } from '$lib/admin/read-all-records';
	import { toasts, confirm } from '$lib/stores';
	import { createAutosave } from '$lib/stores/autosave';
	import { toDateInputValue } from '$lib/utils';
	import { createFilterState } from '$lib/admin/filterState.svelte';
	import { pruneSelection, toggleSelection } from '$lib/admin/selection';
	import { createBulkActions } from '$lib/admin/bulk-mutation';
	import { createListLoader } from '$lib/admin/list-load';
	import ListLoadStatus from '$components/admin/ListLoadStatus.svelte';
	import AIContentHelper from '$components/admin/AIContentHelper.svelte';
	import AutosaveRecoveryBanner from '$components/admin/AutosaveRecoveryBanner.svelte';
	import BulkActionBar from '$components/admin/BulkActionBar.svelte';
	import PageHelp from '$components/admin/PageHelp.svelte';
	import AdminFilters from '$components/admin/AdminFilters.svelte';
	import SingleMediaPicker from '$lib/components/admin/SingleMediaPicker.svelte';
	import VisibilitySelector from '$components/admin/VisibilitySelector.svelte';
	import MarkdownEditor from '$components/admin/MarkdownEditor.svelte';
	import AccordionSection from '$components/admin/forms/AccordionSection.svelte';

	let educations: Education[] = $state([]);
	const listLoad = createListLoader('education');
	const bulk = createBulkActions(listLoad, {
		records: () => collection('education'),
		items: () => educations,
		reload: loadEducations,
		finish: (remaining) => {
			selectedIds = remaining;
			selectMode = remaining.size > 0;
		}
	});
	let loading = $derived($listLoad.loading && !$listLoad.loaded);
	let listLocked = $derived($listLoad.mutating || $listLoad.failed || $listLoad.loading);
	let showForm = $state(false);
	let editingEdu: Education | null = $state(null);
	let memberships: Record<string, { id: string; name: string; slug: string }[]> = $state({});

	let selectMode = $state(false);
	let selectedIds: Set<string> = $state(new Set());

	const filterStore = createFilterState({
		enableSearch: true,
		enableVisibilityFilter: true,
		enableDraftFilter: true,
		enableTagFilter: false,
		searchPlaceholder: 'Search education...'
	});

	let showAdvancedFilters = $state(false);
	let filteredEducations = $derived(
		filterStore.filterItems(
			educations,
			(edu) => `${edu.institution} ${edu.degree || ''} ${edu.field || ''} ${edu.description || ''}`,
			(edu) => edu.visibility,
			(edu) => edu.is_draft,
			() => []
		)
	);
	const autosave = createAutosave<ReturnType<typeof getFormData>>('admin-education', {
		saveDelay: 1500
	});
	let showRecoveryBanner = $state(false);
	let recoveryData: { savedAt: number; isEditing: boolean } | null = $state(null);

	function getFormData() {
		return {
			institution,
			degree,
			field,
			startDate,
			endDate,
			description,
			visibility,
			isDraft,
			sortOrder,
			hasLogoFile: !!(institutionLogoFile && institutionLogoFile.length > 0)
		};
	}

	function restoreFromDraft(data: Partial<ReturnType<typeof getFormData>>) {
		institution = data.institution || '';
		degree = data.degree || '';
		field = data.field || '';
		startDate = data.startDate || '';
		endDate = data.endDate || '';
		description = data.description || '';
		visibility = data.visibility || 'public';
		isDraft = data.isDraft || false;
		sortOrder = data.sortOrder || 0;
	}

	function handleFormChange() {
		if (showForm) {
			autosave.save(getFormData(), !!editingEdu, editingEdu?.id);
		}
	}

	function checkRecoveryDraft() {
		const draft = autosave.loadDraft();
		if (draft?.data && Object.values(draft.data).some((v) => v !== '' && v !== false && v !== 0)) {
			recoveryData = { savedAt: draft.savedAt, isEditing: draft.isEditing || false };
			showRecoveryBanner = true;
		} else {
			showRecoveryBanner = false;
			recoveryData = null;
		}
	}

	onMount(checkRecoveryDraft);

	afterNavigate(({ shallow, type }) => {
		if (shallow && type === 'goto') return;

		showForm = false;
		editingEdu = null;
		selectMode = false;
		selectedIds = new Set();

		checkRecoveryDraft();
	});

	// Form fields
	let institution = $state('');
	let degree = $state('');
	let field = $state('');
	let startDate = $state('');
	let endDate = $state('');
	let description = $state('');
	let visibility = $state('public');
	let isDraft = $state(false);
	let sortOrder = $state(0);
	let institutionLogoFile: FileList | null = $state(null);
	let institutionLogoLibraryUrl = $state('');
	let clearInstitutionLogo = $state(false);
	let logoBackground: 'none' | 'white' | 'light-gray' | 'dark-gray' | 'black' | 'accent' =
		$state('none');
	let saving = $state(false);

	onMount(loadEducations);

	function loadEducations() {
		listLoad.loadMemberships('education', (value) => (memberships = value));
		return listLoad.load(
			(_requestKey, signal) =>
				readAllRecords<Education>(
					getCollectionName('education'),
					{ sort: '-sort_order,-end_date' },
					signal
				),
			(records) => (educations = records)
		);
	}

	function resetForm() {
		institution = '';
		degree = '';
		field = '';
		startDate = '';
		endDate = '';
		description = '';
		visibility = 'public';
		isDraft = false;
		sortOrder = 0;
		institutionLogoFile = null;
		institutionLogoLibraryUrl = '';
		clearInstitutionLogo = false;
		logoBackground = 'none';
		editingEdu = null;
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
				const edu = educations.find((e) => e.id === draft.editingId);
				if (edu) editingEdu = edu;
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

	function openEditForm(edu: Education) {
		editingEdu = edu;
		institution = edu.institution;
		degree = edu.degree || '';
		field = edu.field || '';
		startDate = toDateInputValue(edu.start_date);
		endDate = toDateInputValue(edu.end_date);
		description = edu.description || '';
		visibility = edu.visibility;
		isDraft = edu.is_draft;
		sortOrder = edu.sort_order;
		institutionLogoLibraryUrl = edu.institution_logo_library_url || '';
		clearInstitutionLogo = false;
		logoBackground = edu.logo_background || 'none';
		showForm = true;
	}

	function closeForm() {
		showForm = false;
		resetForm();
		autosave.clearDraft();
	}

	const handleSubmit = listLoad.exclusive(async () => {
		if (!institution.trim()) {
			toasts.add('error', 'Institution name is required');
			return;
		}

		saving = true;
		try {
			// Use FormData for file uploads or clearing files, plain object otherwise
			const hasFile = institutionLogoFile && institutionLogoFile.length > 0;
			const needsClearFile = clearInstitutionLogo && editingEdu?.institution_logo;
			const needsFormData = hasFile || needsClearFile;

			if (needsFormData) {
				const formData = new FormData();
				formData.append('institution', institution.trim());
				formData.append('degree', degree.trim());
				formData.append('field', field.trim());
				formData.append('start_date', startDate ? new Date(startDate).toISOString() : '');
				formData.append('end_date', endDate ? new Date(endDate).toISOString() : '');
				formData.append('description', description.trim());
				formData.append('visibility', visibility);
				formData.append('is_draft', String(isDraft));
				formData.append('sort_order', String(sortOrder));
				formData.append('logo_background', logoBackground);

				if (hasFile) {
					formData.append('institution_logo', institutionLogoFile![0]);
					// Clear library URL when uploading a new file
					formData.append('institution_logo_library_url', '');
				} else if (needsClearFile) {
					// Clear existing file - PocketBase accepts empty string to remove file
					formData.append('institution_logo', '');
					formData.append('institution_logo_library_url', institutionLogoLibraryUrl || '');
				}

				if (editingEdu) {
					await collection('education').update(editingEdu.id, formData);
					toasts.add('success', 'Education updated successfully');
				} else {
					await collection('education').create(formData);
					toasts.add('success', 'Education created successfully');
				}
			} else {
				const data: Record<string, unknown> = {
					institution: institution.trim(),
					degree: degree.trim(),
					field: field.trim(),
					start_date: startDate ? new Date(startDate).toISOString() : null,
					end_date: endDate ? new Date(endDate).toISOString() : null,
					description: description.trim(),
					visibility,
					is_draft: isDraft,
					sort_order: sortOrder,
					logo_background: logoBackground,
					institution_logo_library_url: institutionLogoLibraryUrl || null
				};

				if (editingEdu) {
					await collection('education').update(editingEdu.id, data);
					toasts.add('success', 'Education updated successfully');
				} else {
					await collection('education').create(data);
					toasts.add('success', 'Education created successfully');
				}
			}

			closeForm();
			await loadEducations();
		} catch (err) {
			console.error('Failed to save education:', err);
			toasts.add('error', 'Failed to save education');
		} finally {
			saving = false;
		}
	});

	const deleteEducation = listLoad.exclusive(async (edu: Education) => {
		const confirmed = await confirm({
			title: 'Delete Education',
			message: `Are you sure you want to delete "${edu.degree} at ${edu.institution}"? This action cannot be undone.`,
			confirmText: 'Delete',
			danger: true
		});
		if (!confirmed) {
			return;
		}

		try {
			await collection('education').delete(edu.id);
			toasts.add('success', 'Education deleted');
			await loadEducations();
		} catch (err) {
			console.error('Failed to delete education:', err);
			toasts.add('error', 'Failed to delete education');
		}
	});

	const togglePublish = listLoad.exclusive(async (edu: Education) => {
		try {
			await collection('education').update(edu.id, {
				is_draft: !edu.is_draft
			});
			toasts.add('success', edu.is_draft ? 'Education published' : 'Education unpublished');
			await loadEducations();
		} catch (err) {
			console.error('Failed to toggle publish:', err);
			toasts.add('error', 'Failed to update education');
		}
	});

	function formatDateRange(start: string | undefined, end: string | undefined): string {
		if (!start && !end) return '';
		const startStr = start ? new Date(start).getFullYear().toString() : '';
		const endStr = end ? new Date(end).getFullYear().toString() : 'Present';
		if (!startStr) return endStr;
		return `${startStr} - ${endStr}`;
	}

	$effect(() => {
		const visibleSelection = pruneSelection(
			selectedIds,
			filteredEducations.map((edu) => edu.id)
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
		selectedIds = new Set(filteredEducations.map((edu) => edu.id));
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
				title: 'Delete Education',
				message: `Are you sure you want to delete ${ids.length} education item(s)? This action cannot be undone.`,
				confirmText: 'Delete All',
				danger: true
			})
		);
	}
</script>

<svelte:head>
	<title>{$t('admin.content.education.title')} | {$brandName}</title>
</svelte:head>

<div class="max-w-5xl mx-auto">
	<PageHelp pageKey="education">
		<p>{@html $t('admin.content.education.help_text')}</p>
		<p>{$t('admin.content.education.help_tip_1')}</p>
	</PageHelp>

	{#if showRecoveryBanner && recoveryData && $listLoad.loaded && !$listLoad.loading && !$listLoad.failed && !$listLoad.mutating}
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
				totalCount={filteredEducations.length}
				on:selectAll={selectAll}
				on:clearSelection={clearSelection}
				on:setVisibility={(e) => bulkSetVisibility(e.detail)}
				on:delete={bulkDelete}
				on:cancel={toggleSelectMode}
			/>
		</fieldset>
	{/if}

	<div class="flex items-center justify-between mb-6">
		<h1 class="text-2xl font-bold text-gray-900 dark:text-white">
			{$t('admin.content.education.title')}
		</h1>
		<div class="flex items-center gap-2">
			{#if educations.length > 0}
				<button
					class="btn {selectMode ? 'btn-secondary' : 'btn-ghost'}"
					disabled={$listLoad.mutating}
					onclick={toggleSelectMode}
				>
					{selectMode ? $t('admin.content.common.cancel') : $t('admin.content.common.select')}
				</button>
			{/if}
			<button class="btn btn-primary" disabled={$listLoad.failed} onclick={openNewForm}>
				{$t('admin.content.common.new_button', {
					values: { type: $t('admin.content.education.title') }
				})}
			</button>
		</div>
	</div>

	<AdminFilters bind:showAdvanced={showAdvancedFilters} {filterStore} availableTags={[]} />

	<ListLoadStatus
		status={$listLoad}
		label={$t('admin.content.education.title').toLowerCase()}
		onretry={loadEducations}
	/>
	{#if $listLoad.ancillaryFailed}
		<button type="button" class="btn btn-secondary btn-sm mb-4" onclick={listLoad.retryAncillary}>
			{$t('admin.list_status.retry_supporting')}
		</button>
	{/if}

	{#if loading}
		<div class="card p-8 text-center">
			<div class="animate-pulse">
				{$t('admin.content.common.loading', {
					values: { type: $t('admin.content.education.title').toLowerCase() }
				})}
			</div>
		</div>
	{:else if showForm}
		<!-- Education Form -->
		<form onsubmit={preventDefault(handleSubmit)} oninput={handleFormChange} class="space-y-6">
			<div class="card p-6 space-y-4">
				<div class="flex items-center justify-between">
					<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
						{editingEdu
							? $t('admin.content.common.form_title_edit', {
									values: { type: $t('admin.content.education.title') }
								})
							: $t('admin.content.common.form_title_new', {
									values: { type: $t('admin.content.education.title') }
								})}
					</h2>

					<button
						type="button"
						class="text-gray-500 hover:text-gray-700"
						onclick={closeForm}
						aria-label={$t('shared.aria.close_form')}
					>
						<svg
							class="w-5 h-5"
							fill="none"
							viewBox="0 0 24 24"
							stroke="currentColor"
							aria-hidden="true"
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

				<div>
					<label for="institution" class="label"
						>{$t('admin.content.education.institution_label')}
						{$t('admin.content.common.required_field')}</label
					>
					<input
						type="text"
						id="institution"
						bind:value={institution}
						class="input"
						placeholder="Stanford University"
						required
					/>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<SingleMediaPicker
							label={$t('admin.content.education.institution_logo_label')}
							helpText={$t('admin.content.education.institution_logo_help')}
							bind:value={institutionLogoLibraryUrl}
							bind:fileInput={institutionLogoFile}
							bind:clearExisting={clearInstitutionLogo}
							currentFileUrl={editingEdu?.institution_logo
								? pb.files.getUrl(editingEdu, editingEdu.institution_logo, { thumb: '64x64' })
								: ''}
							currentFileName={editingEdu?.institution_logo || ''}
							imagesOnly={true}
						/>
					</div>
					<div>
						<label for="logo_background" class="label"
							>{$t('admin.content.education.logo_background_label')}</label
						>
						<select id="logo_background" bind:value={logoBackground} class="input">
							<option value="none">{$t('admin.content.common.logo_background.none')}</option>
							<option value="white">{$t('admin.content.common.logo_background.white')}</option>
							<option value="light-gray"
								>{$t('admin.content.common.logo_background.light_gray')}</option
							>
							<option value="dark-gray"
								>{$t('admin.content.common.logo_background.dark_gray')}</option
							>
							<option value="black">{$t('admin.content.common.logo_background.black')}</option>
							<option value="accent">{$t('admin.content.common.logo_background.accent')}</option>
						</select>
						<p class="text-xs text-gray-500 dark:text-gray-400 mt-1">
							{$t('admin.content.education.logo_background_help')}
						</p>
					</div>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label for="degree" class="label">{$t('admin.content.education.degree_label')}</label>
						<input
							type="text"
							id="degree"
							bind:value={degree}
							class="input"
							placeholder={$t('admin.content.education.degree_placeholder')}
						/>
					</div>

					<div>
						<label for="field" class="label">{$t('admin.content.education.field_label')}</label>
						<input
							type="text"
							id="field"
							bind:value={field}
							class="input"
							placeholder={$t('admin.content.education.field_placeholder')}
						/>
					</div>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label for="start_date" class="label"
							>{$t('admin.content.education.start_date_label')}</label
						>
						<input
							type="text"
							id="start_date"
							bind:value={startDate}
							placeholder={$t('admin.content.education.start_date_placeholder')}
							class="input"
						/>
					</div>

					<div>
						<label for="end_date" class="label"
							>{$t('admin.content.education.end_date_label')}</label
						>
						<input
							type="text"
							id="end_date"
							bind:value={endDate}
							placeholder={$t('admin.content.education.end_date_placeholder')}
							class="input"
						/>
						<p class="text-xs text-gray-500 mt-1">{$t('admin.content.education.end_date_help')}</p>
					</div>
				</div>

				<div>
					<div class="flex items-center justify-between mb-2">
						<label for="description" class="label mb-0"
							>{$t('admin.content.common.description_label')}</label
						>
						<AIContentHelper
							fieldType="description"
							content={description}
							context={{ degree, field, institution }}
							on:apply={(e) => (description = e.detail.content)}
						/>
					</div>
					<MarkdownEditor
						bind:value={description}
						toolbar="compact"
						minHeight="100px"
						placeholder={$t('admin.content.education.description_placeholder')}
					/>
					<p class="text-xs text-gray-500 mt-1">{$t('admin.content.common.markdown_supported')}</p>
				</div>
			</div>

			<AccordionSection title={$t('admin.content.common.settings_section')} open={false}>
				<div class="space-y-4">
					<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
						<VisibilitySelector bind:value={visibility} />

						<div>
							<label for="sort_order" class="label"
								>{$t('admin.content.common.sort_order_label')}</label
							>
							<input type="number" id="sort_order" bind:value={sortOrder} class="input" min="0" />
							<p class="text-xs text-gray-500 mt-1">{$t('admin.content.common.sort_order_help')}</p>
						</div>
					</div>

					<div class="flex items-center gap-2">
						<input
							type="checkbox"
							id="is_draft"
							bind:checked={isDraft}
							class="w-4 h-4 text-primary-600 rounded border-gray-300"
						/>
						<label for="is_draft" class="text-sm text-gray-700 dark:text-gray-300">
							{$t('admin.content.common.is_draft_label')}
						</label>
					</div>
				</div>
			</AccordionSection>

			<div class="flex justify-end gap-3">
				<button type="button" class="btn btn-secondary" onclick={closeForm}
					>{$t('shared.actions.cancel')}</button
				>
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
					{editingEdu
						? $t('admin.content.common.update_button', {
								values: { type: $t('admin.content.education.title') }
							})
						: $t('admin.content.common.create_button', {
								values: { type: $t('admin.content.education.title') }
							})}
				</button>
			</div>
		</form>
	{:else if !$listLoad.loaded}
		<!-- ListLoadStatus above owns the unavailable state. -->
	{:else if educations.length === 0}
		<div class="card p-8 text-center">
			<svg
				class="w-12 h-12 mx-auto text-gray-400 mb-4"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
			>
				<path d="M12 14l9-5-9-5-9 5 9 5z"></path>

				<path
					d="M12 14l6.16-3.422a12.083 12.083 0 01.665 6.479A11.952 11.952 0 0012 20.055a11.952 11.952 0 00-6.824-2.998 12.078 12.078 0 01.665-6.479L12 14z"
				></path>

				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M12 14l9-5-9-5-9 5 9 5zm0 0l6.16-3.422a12.083 12.083 0 01.665 6.479A11.952 11.952 0 0012 20.055a11.952 11.952 0 00-6.824-2.998 12.078 12.078 0 01.665-6.479L12 14zm-4 6v-7.5l4-2.222"
				></path>
			</svg>
			<h3 class="text-lg font-medium text-gray-900 dark:text-white mb-2">No education added yet</h3>
			<p class="text-gray-500 dark:text-gray-400 mb-4">
				Add your educational background, degrees, and certifications.
			</p>
			<button class="btn btn-primary" onclick={openNewForm}> + Add Your First Education </button>
		</div>
	{:else if filteredEducations.length === 0}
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
				No education matches your filters
			</h3>
			<p class="text-gray-500 dark:text-gray-400 mb-4">
				Try adjusting your search or filter criteria.
			</p>
			<button class="btn btn-secondary" onclick={() => filterStore.clearAllFilters()}>
				Clear All Filters
			</button>
		</div>
	{:else}
		<fieldset class="contents" disabled={listLocked}>
			<!-- Education List -->
			<div class="space-y-4">
				{#each filteredEducations as edu (edu.id)}
					<div
						class="card p-4 {selectMode && selectedIds.has(edu.id)
							? 'ring-2 ring-primary-500'
							: ''}"
					>
						<div class="flex items-start justify-between gap-4">
							{#if selectMode}
								<input
									type="checkbox"
									aria-label={$t('admin.bulk_actions.select_item', {
										values: { item: edu.degree || edu.institution }
									})}
									checked={selectedIds.has(edu.id)}
									onchange={() => toggleSelect(edu.id)}
									class="mt-1 w-5 h-5 text-primary-600 rounded border-gray-300"
								/>
							{/if}
							<div class="flex-1 min-w-0">
								<div class="flex items-center gap-2 flex-wrap">
									<h3 class="font-medium text-gray-900 dark:text-white">
										{edu.degree || 'Education'}
										{#if edu.field}
											<span class="text-gray-500 dark:text-gray-400 font-normal"
												>in {edu.field}</span
											>
										{/if}
									</h3>
									{#if edu.is_draft}
										<span
											class="px-2 py-0.5 text-xs bg-yellow-100 dark:bg-yellow-900 text-yellow-800 dark:text-yellow-200 rounded"
										>
											Draft
										</span>
									{/if}
									{#if edu.visibility !== 'public'}
										<span
											class="px-2 py-0.5 text-xs bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400 rounded"
										>
											{edu.visibility}
										</span>
									{/if}
									{#if !edu.end_date}
										<span
											class="px-2 py-0.5 text-xs bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200 rounded"
										>
											Current
										</span>
									{/if}
								</div>

								{#if memberships[edu.id]?.length}
									<div class="flex flex-wrap gap-1 mt-2">
										{#each memberships[edu.id].slice(0, 3) as viewRef}
											<a
												href={`/admin/views/${viewRef.id}`}
												target="_blank"
												class="px-2 py-0.5 text-xs rounded bg-gray-100 dark:bg-gray-800 text-gray-700 dark:text-gray-200 hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors"
												title={`Open view: ${viewRef.name}`}
											>
												{viewRef.slug || viewRef.name}
											</a>
										{/each}
										{#if memberships[edu.id].length > 3}
											<span class="px-2 py-0.5 text-xs text-gray-500 dark:text-gray-400">
												+{memberships[edu.id].length - 3}
											</span>
										{/if}
									</div>
								{:else if $listLoad.membershipsKnown}
									<p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Not in any view</p>
								{/if}

								<div
									class="flex flex-wrap items-center gap-x-3 gap-y-1 mt-1 text-sm text-gray-500 dark:text-gray-400"
								>
									<span class="flex items-center gap-1">
										<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path d="M12 14l9-5-9-5-9 5 9 5z"></path>

											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M12 14l9-5-9-5-9 5 9 5zm0 0v7"
											></path>
										</svg>
										{edu.institution}
									</span>
									{#if edu.start_date || edu.end_date}
										<span class="flex items-center gap-1">
											<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
												<path
													stroke-linecap="round"
													stroke-linejoin="round"
													stroke-width="2"
													d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
												></path>
											</svg>
											{formatDateRange(edu.start_date, edu.end_date)}
										</span>
									{/if}
								</div>

								{#if edu.description}
									<p class="text-sm text-gray-600 dark:text-gray-400 mt-2 line-clamp-2">
										{edu.description}
									</p>
								{/if}
							</div>

							<div class="flex items-center gap-2">
								<button
									class="p-3 text-gray-500 hover:text-gray-700 dark:hover:text-gray-300"
									onclick={() => togglePublish(edu)}
									title={edu.is_draft ? 'Publish' : 'Unpublish'}
								>
									{#if edu.is_draft}
										<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
											></path>

											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z"
											></path>
										</svg>
									{:else}
										<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.542 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21"
											></path>
										</svg>
									{/if}
								</button>
								<button
									class="p-3 text-gray-500 hover:text-blue-600"
									onclick={() => openEditForm(edu)}
									title="Edit"
								>
									<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"
										></path>
									</svg>
								</button>
								<button
									class="p-3 text-gray-500 hover:text-red-600"
									onclick={() => deleteEducation(edu)}
									title="Delete"
								>
									<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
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
				{/each}
			</div>
		</fieldset>
	{/if}
</div>
