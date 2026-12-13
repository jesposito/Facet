<script lang="ts">
	import { inactiveZone, loadDragActions } from '$lib/admin/drag';
	import { preventDefault } from 'svelte/legacy';
	import { onMount, tick } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { browser } from '$app/env';
	import { flip } from 'svelte/animate';
	import ReorderAnnouncer from '$lib/components/admin/ReorderAnnouncer.svelte';
	import { type CustomContent, getFileUrl } from '$lib/pocketbase';
	import { t } from 'svelte-i18n';
	import { brandName } from '$lib/stores/plan';
	import { collection, getCollectionName } from '$lib/stores/demo';
	import { readAllRecords } from '$lib/admin/read-all-records';
	import { toasts, confirm } from '$lib/stores';
	import { createAutosave } from '$lib/stores/autosave';
	import { createFilterState } from '$lib/admin/filterState.svelte';
	import { pruneSelection, toggleSelection } from '$lib/admin/selection';
	import { createBulkActions, saveSortOrders } from '$lib/admin/bulk-mutation';
	import { createListLoader } from '$lib/admin/list-load';
	import ListLoadStatus from '$components/admin/ListLoadStatus.svelte';
	import AIContentHelper from '$components/admin/AIContentHelper.svelte';
	import AutosaveRecoveryBanner from '$components/admin/AutosaveRecoveryBanner.svelte';
	import BulkActionBar from '$components/admin/BulkActionBar.svelte';
	import MultiMediaPicker from '$lib/components/admin/MultiMediaPicker.svelte';
	import SingleMediaPicker from '$lib/components/admin/SingleMediaPicker.svelte';
	import PageHelp from '$components/admin/PageHelp.svelte';
	import AdminTagBadge from '$components/admin/AdminTagBadge.svelte';
	import AdminTagSelector from '$components/admin/AdminTagSelector.svelte';
	import AdminFilters from '$components/admin/AdminFilters.svelte';
	import MarkdownEditor from '$components/admin/MarkdownEditor.svelte';
	import VisibilitySelector from '$components/admin/VisibilitySelector.svelte';

	let items: CustomContent[] = $state([]);
	const listLoad = createListLoader('custom_content');
	const bulk = createBulkActions(listLoad, {
		records: () => collection('custom_content'),
		items: () => items,
		reload: loadItems,
		finish: (remaining) => {
			selectedIds = remaining;
			selectMode = remaining.size > 0;
		}
	});
	let loading = $derived($listLoad.loading && !$listLoad.loaded);
	let listLocked = $derived($listLoad.mutating || $listLoad.failed || $listLoad.loading);
	let showForm = $state(false);
	let editingItem: CustomContent | null = $state(null);
	let memberships: Record<string, { id: string; name: string; slug: string }[]> = $state({});

	// Form fields
	let title = $state('');
	let content = $state('');
	let visibility = $state('public');
	let isDraft = $state(false);
	let sortOrder = $state(0);
	let coverImageFile: FileList | null = $state(null);
	let coverImageLibraryUrl = $state('');
	let clearCoverImage = $state(false);
	let saving = $state(false);
	let adminTagIds: string[] = $state([]);

	// Media library refs
	let mediaRefs: string[] = $state([]);
	let mediaPickerRef: MultiMediaPicker | undefined = $state();

	let selectMode = $state(false);
	let selectedIds: Set<string> = $state(new Set());

	let reorderMode = $state(false);
	let reorderItems: Array<{ id: string; title: string; is_draft: boolean }> = $state([]);
	let savingOrder = $state(false);
	const flipDurationMs = 200;

	// Shared screen-reader announcer for keyboard + drag reorder (DRY).
	let reorderAnnouncer = $state<ReorderAnnouncer | undefined>(undefined);

	let dndzone = $state.raw(inactiveZone);
	let dndLoaded = $state(false);

	const filterStore = createFilterState({
		enableSearch: true,
		enableVisibilityFilter: true,
		enableDraftFilter: true,
		enableTagFilter: true,
		searchPlaceholder: 'Search custom content...'
	});
	let availableTags: Array<{ id: string; name: string; color: string }> = $state([]);
	let showAdvancedFilters = $state(false);

	const autosave = createAutosave<ReturnType<typeof getFormData>>('admin-custom-content', {
		saveDelay: 1500
	});
	let showRecoveryBanner = $state(false);
	let recoveryData: { savedAt: number; isEditing: boolean } | null = $state(null);

	function getFormData() {
		return { title, content, visibility, isDraft, sortOrder, mediaRefs, coverImageLibraryUrl };
	}

	function restoreFromDraft(data: Partial<ReturnType<typeof getFormData>>) {
		title = data.title || '';
		content = data.content || '';
		visibility = data.visibility || 'public';
		isDraft = data.isDraft || false;
		sortOrder = data.sortOrder || 0;
		mediaRefs = data.mediaRefs || [];
		coverImageLibraryUrl = data.coverImageLibraryUrl || '';
	}

	function handleFormChange() {
		if (showForm) {
			autosave.save(getFormData(), !!editingItem, editingItem?.id);
		}
	}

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

	onMount(checkRecoveryDraft);

	afterNavigate(({ shallow, type }) => {
		if (shallow && type === 'goto') return;

		showForm = false;
		editingItem = null;
		selectMode = false;
		selectedIds = new Set();

		checkRecoveryDraft();
	});

	onMount(loadItems);
	onMount(loadAvailableTags);
	onMount(async () => {
		if (browser) {
			const { dndzone: dnd } = await loadDragActions();
			dndzone = dnd;
			dndLoaded = true;
		}
	});

	function loadAvailableTags() {
		return listLoad.loadAncillary(
			'tags',
			(_requestKey, signal) =>
				readAllRecords<{ id: string; name: string; color: string }>(
					getCollectionName('admin_tags'),
					{ sort: 'sort_order,name' },
					signal
				),
			(records) => {
				availableTags = records.map((tag) => ({
					id: tag.id,
					name: tag.name,
					color: tag.color
				}));
			}
		);
	}

	let filteredItems = $derived(
		filterStore.filterItems(
			items,
			(item) => `${item.title} ${item.content || ''}`,
			(item) => item.visibility,
			(item) => item.is_draft,
			(item) => item.admin_tags || []
		)
	);

	function loadItems() {
		listLoad.loadMemberships('custom_content', (value) => (memberships = value));
		return listLoad.load(
			(_requestKey, signal) =>
				readAllRecords<CustomContent>(
					getCollectionName('custom_content'),
					{ sort: 'sort_order', expand: 'admin_tags' },
					signal
				),
			(records) => (items = records)
		);
	}

	function resetForm() {
		title = '';
		content = '';
		visibility = 'public';
		isDraft = false;
		sortOrder = 0;
		coverImageFile = null;
		coverImageLibraryUrl = '';
		clearCoverImage = false;
		editingItem = null;
		adminTagIds = [];
		mediaRefs = [];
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
				const item = items.find((i) => i.id === draft.editingId);
				if (item) editingItem = item;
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

	function openEditForm(item: CustomContent) {
		editingItem = item;
		title = item.title;
		content = item.content || '';
		visibility = item.visibility;
		isDraft = item.is_draft;
		sortOrder = item.sort_order;
		adminTagIds = item.admin_tags || [];
		coverImageFile = null;
		coverImageLibraryUrl = item.cover_image_library_url || '';
		clearCoverImage = false;
		mediaRefs = item.media_refs || [];
		showForm = true;
	}

	function closeForm() {
		showForm = false;
		resetForm();
		autosave.clearDraft();
	}

	const handleSubmit = listLoad.exclusive(async () => {
		if (!title.trim()) {
			toasts.add('error', 'Title is required');
			return;
		}

		saving = true;
		try {
			const formData = new FormData();
			formData.append('title', title.trim());
			formData.append('content', content);
			formData.append('visibility', visibility);
			formData.append('is_draft', String(isDraft));
			formData.append('sort_order', String(sortOrder));

			// Handle admin tags
			if (adminTagIds.length > 0) {
				adminTagIds.forEach((tagId) => formData.append('admin_tags', tagId));
			}

			// Handle cover image - file upload takes priority, then library URL, then clearing
			if (coverImageFile && coverImageFile.length > 0) {
				formData.append('cover_image', coverImageFile[0]);
				formData.append('cover_image_library_url', ''); // Clear library URL when uploading file
			} else if (clearCoverImage && editingItem?.cover_image) {
				// Clear existing file
				formData.append('cover_image', '');
				formData.append('cover_image_library_url', '');
			} else {
				// Keep or set library URL
				formData.append('cover_image_library_url', coverImageLibraryUrl || '');
			}

			// Handle media library refs
			const resolvedRefs = mediaPickerRef
				? await mediaPickerRef.resolveMediaRefs(mediaRefs)
				: mediaRefs;
			formData.append('media_refs', JSON.stringify(resolvedRefs));

			if (editingItem) {
				await collection('custom_content').update(editingItem.id, formData);
				toasts.add('success', 'Custom content updated successfully');
			} else {
				await collection('custom_content').create(formData);
				toasts.add('success', 'Custom content created successfully');
			}

			closeForm();
			await loadItems();
		} catch (err) {
			console.error('Failed to save custom content:', err);
			toasts.add('error', 'Failed to save custom content');
		} finally {
			saving = false;
		}
	});

	const deleteItem = listLoad.exclusive(async (item: CustomContent) => {
		const confirmed = await confirm({
			title: 'Delete Custom Content',
			message: `Are you sure you want to delete "${item.title}"? This action cannot be undone.`,
			confirmText: 'Delete',
			danger: true
		});
		if (!confirmed) return;

		try {
			await collection('custom_content').delete(item.id);
			toasts.add('success', 'Custom content deleted');
			await loadItems();
		} catch (err) {
			console.error('Failed to delete custom content:', err);
			toasts.add('error', 'Failed to delete custom content');
		}
	});

	const togglePublish = listLoad.exclusive(async (item: CustomContent) => {
		try {
			const newDraftState = !item.is_draft;
			await collection('custom_content').update(item.id, {
				is_draft: newDraftState
			});
			toasts.add('success', newDraftState ? 'Content set to draft' : 'Content published');
			await loadItems();
		} catch (err) {
			console.error('Failed to toggle publish:', err);
			toasts.add('error', 'Failed to update custom content');
		}
	});

	$effect(() => {
		const visibleSelection = pruneSelection(
			selectedIds,
			filteredItems.map((item) => item.id)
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
		selectedIds = new Set(filteredItems.map((item) => item.id));
	}
	function clearSelection() {
		selectedIds = new Set();
	}

	function bulkSetVisibility(vis: 'public' | 'unlisted' | 'private') {
		return bulk.setVisibility(Array.from(selectedIds), vis);
	}

	function bulkDelete() {
		const ids = Array.from(selectedIds);
		return bulk.delete(ids, () =>
			confirm({
				title: 'Delete Custom Content',
				message: `Are you sure you want to delete ${ids.length} item(s)? This action cannot be undone.`,
				confirmText: 'Delete All',
				danger: true
			})
		);
	}

	// Reorder mode functions
	function enterReorderMode() {
		if (!listLoad.canMutate()) return;
		reorderItems = items.map((i) => ({ id: i.id, title: i.title, is_draft: i.is_draft }));
		reorderMode = true;
	}

	function cancelReorder() {
		reorderMode = false;
		reorderItems = [];
	}

	function handleDndConsider(e: CustomEvent<{ items: typeof reorderItems }>) {
		reorderItems = e.detail.items;
	}

	function handleDndFinalize(
		e: CustomEvent<{ items: typeof reorderItems; info?: { id?: string } }>
	) {
		reorderItems = e.detail.items;
		// Announce the dropped item's new position for screen-reader users.
		const droppedId = e.detail.info?.id;
		const droppedIdx = reorderItems.findIndex((i) => i.id === droppedId);
		if (droppedIdx !== -1) {
			announceReorder(reorderItems[droppedIdx].title, droppedIdx + 1, reorderItems.length);
		}
	}

	// Announce a reorder change for screen-reader users (position is 1-based).
	function announceReorder(title: string, position: number, total: number) {
		reorderAnnouncer?.announce(
			$t('admin.content.common.reorder_announce', {
				values: { item: title, position, total }
			})
		);
	}

	// Keyboard-accessible reorder (complements drag). Swaps within reorderItems;
	// saveOrder() persists the new index order as sort_order.
	async function moveReorderItem(index: number, direction: 'up' | 'down', btn: HTMLButtonElement) {
		const targetIdx = direction === 'up' ? index - 1 : index + 1;
		if (targetIdx < 0 || targetIdx >= reorderItems.length) return;
		const moved = reorderItems[index];
		const next = [...reorderItems];
		[next[index], next[targetIdx]] = [next[targetIdx], next[index]];
		reorderItems = next;
		announceReorder(moved.title, targetIdx + 1, reorderItems.length);

		// Keyed {#each} keeps focus on the moving button; redirect at a boundary.
		await tick();
		if (btn.disabled) {
			const opposite = direction === 'up' ? 'down' : 'up';
			btn.parentElement?.querySelector<HTMLButtonElement>(`[data-move="${opposite}"]`)?.focus();
		}
	}

	const saveOrder = listLoad.exclusive(async () => {
		savingOrder = true;
		try {
			const saved = await saveSortOrders(
				() => collection('custom_content'),
				() => items,
				reorderItems.map((item, index) => ({ id: item.id, sort_order: index })),
				loadItems
			);
			if (!saved) return;
			toasts.add('success', 'Order saved');
			reorderMode = false;
		} finally {
			savingOrder = false;
		}
	});

	function getCoverImageUrl(item: CustomContent): string {
		// Prefer library URL over direct upload
		const libraryUrl = item.cover_image_library_url;
		if (libraryUrl) return libraryUrl;
		if (!item.cover_image) return '';
		return getFileUrl({ id: item.id, collectionName: 'custom_content' }, item.cover_image);
	}
</script>

<svelte:head>
	<title>{$t('admin.content.custom.title')} | {$brandName}</title>
</svelte:head>

<div class="max-w-5xl mx-auto">
	<PageHelp pageKey="custom-content">
		{@html $t('admin.content.custom.help_text')}
		<p>{$t('admin.content.custom.help_tip_1')}</p>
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
				totalCount={filteredItems.length}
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
			{$t('admin.content.custom.title')}
		</h1>
		<div class="flex items-center gap-2">
			{#if items.length > 1 && !showForm}
				<button
					class="btn {reorderMode ? 'btn-secondary' : 'btn-ghost'}"
					onclick={reorderMode ? cancelReorder : enterReorderMode}
				>
					{reorderMode ? 'Cancel' : 'Reorder'}
				</button>
			{/if}
			{#if items.length > 0 && !reorderMode}
				<button
					class="btn {selectMode ? 'btn-secondary' : 'btn-ghost'}"
					disabled={$listLoad.mutating}
					onclick={toggleSelectMode}
				>
					{selectMode ? $t('admin.content.common.cancel') : $t('admin.content.common.select')}
				</button>
			{/if}
			{#if !reorderMode}
				<button class="btn btn-primary" disabled={$listLoad.failed} onclick={openNewForm}>
					{$t('admin.content.common.new_button', {
						values: { type: $t('admin.content.custom.title') }
					})}
				</button>
			{/if}
		</div>
	</div>

	{#if !reorderMode}
		<AdminFilters bind:showAdvanced={showAdvancedFilters} {filterStore} {availableTags} />
	{/if}

	<ListLoadStatus
		status={$listLoad}
		label={$t('admin.content.custom.title').toLowerCase()}
		onretry={loadItems}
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
					values: { type: $t('admin.content.custom.title').toLowerCase() }
				})}
			</div>
		</div>
	{:else if reorderMode}
		<!-- Reorder Mode -->
		<div class="card p-4">
			<!-- Polite live region for keyboard + drag reorder announcements -->
			<ReorderAnnouncer bind:this={reorderAnnouncer} />
			<p class="text-sm text-gray-600 dark:text-gray-400 mb-4">
				Drag and drop to reorder. Click "Save Order" when done.
			</p>
			{#if dndLoaded}
				<div
					use:dndzone={{ items: reorderItems, flipDurationMs }}
					onconsider={handleDndConsider}
					onfinalize={handleDndFinalize}
					class="space-y-2"
				>
					{#each reorderItems as item, itemIdx (item.id)}
						<div
							animate:flip={{ duration: flipDurationMs }}
							class="flex items-center gap-3 p-3 bg-gray-50 dark:bg-gray-800 rounded-lg cursor-grab active:cursor-grabbing"
						>
							<svg
								class="w-5 h-5 text-gray-400"
								fill="none"
								viewBox="0 0 24 24"
								stroke="currentColor"
							>
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									stroke-width="2"
									d="M4 8h16M4 16h16"
								></path>
							</svg>
							<!-- Keyboard-accessible reorder controls (complement drag). Stop
							     pointer/touch events so pressing a button never starts a drag. -->
							<!-- svelte-ignore a11y_no_static_element_interactions -->
							<div
								class="flex flex-col flex-shrink-0 cursor-default"
								onpointerdown={(e) => e.stopPropagation()}
								onmousedown={(e) => e.stopPropagation()}
								ontouchstart={(e) => e.stopPropagation()}
							>
								<button
									type="button"
									data-move="up"
									class="p-0.5 rounded hover:bg-gray-200 dark:hover:bg-gray-700 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30 disabled:cursor-not-allowed"
									disabled={itemIdx === 0}
									onclick={(e) => moveReorderItem(itemIdx, 'up', e.currentTarget)}
									aria-label={$t('admin.content.common.reorder_move_up', {
										values: { item: item.title }
									})}
								>
									<svg
										class="w-4 h-4"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
										stroke-width="2.5"
										aria-hidden="true"
									>
										<path stroke-linecap="round" stroke-linejoin="round" d="M5 15l7-7 7 7"></path>
									</svg>
								</button>
								<button
									type="button"
									data-move="down"
									class="p-0.5 rounded hover:bg-gray-200 dark:hover:bg-gray-700 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30 disabled:cursor-not-allowed"
									disabled={itemIdx === reorderItems.length - 1}
									onclick={(e) => moveReorderItem(itemIdx, 'down', e.currentTarget)}
									aria-label={$t('admin.content.common.reorder_move_down', {
										values: { item: item.title }
									})}
								>
									<svg
										class="w-4 h-4"
										fill="none"
										viewBox="0 0 24 24"
										stroke="currentColor"
										stroke-width="2.5"
										aria-hidden="true"
									>
										<path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"></path>
									</svg>
								</button>
							</div>
							<span class="font-medium text-gray-900 dark:text-white">{item.title}</span>
							{#if item.is_draft}
								<span
									class="px-2 py-0.5 text-xs font-medium bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200 rounded"
								>
									Draft
								</span>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
			<div class="flex justify-end gap-2 mt-4">
				<button class="btn btn-secondary" onclick={cancelReorder}>Cancel</button>
				<button class="btn btn-primary" onclick={saveOrder} disabled={savingOrder}>
					{savingOrder ? 'Saving...' : 'Save Order'}
				</button>
			</div>
		</div>
	{:else if showForm}
		<!-- Custom Content Form -->
		<form onsubmit={preventDefault(handleSubmit)} oninput={handleFormChange} class="space-y-6">
			<div class="card p-6 space-y-4">
				<div class="flex items-center justify-between">
					<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
						{editingItem ? 'Edit Custom Content' : 'New Custom Content'}
					</h2>
					<button
						type="button"
						class="text-gray-500 hover:text-gray-700"
						onclick={closeForm}
						aria-label={$t('shared.aria.close_form')}
					>
						<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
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
					<label for="title" class="label">Title / Header *</label>
					<input
						type="text"
						id="title"
						bind:value={title}
						class="input"
						placeholder="About Me, My Philosophy, etc."
						required
					/>
					<p class="text-xs text-gray-500 mt-1">This will be the section header when displayed</p>
				</div>

				<div>
					<div class="flex items-center justify-between mb-2">
						<label for="content" class="label mb-0">Content (Markdown)</label>
						<AIContentHelper
							fieldType="content"
							{content}
							context={{ title }}
							on:apply={(e) => (content = e.detail.content)}
							size="sm"
						/>
					</div>
					<MarkdownEditor
						bind:value={content}
						toolbar="full"
						minHeight="200px"
						placeholder="Write your content here... (Markdown supported)"
					/>
				</div>

				<div>
					<SingleMediaPicker
						label="Cover Image"
						helpText="Displayed in content grids and as the header image"
						bind:value={coverImageLibraryUrl}
						bind:fileInput={coverImageFile}
						bind:clearExisting={clearCoverImage}
						currentFileUrl={editingItem ? getCoverImageUrl(editingItem) : ''}
						currentFileName={editingItem?.cover_image || ''}
						imagesOnly={true}
						onchange={handleFormChange}
					/>
				</div>

				<MultiMediaPicker
					bind:this={mediaPickerRef}
					bind:value={mediaRefs}
					label={$t('admin.content.common.attached_media')}
					helpText="Select media from your library to attach to this content"
				/>
			</div>

			<div class="card p-6 space-y-4">
				<h2 class="text-lg font-semibold text-gray-900 dark:text-white">Publishing</h2>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<VisibilitySelector bind:value={visibility} />

					<div>
						<label for="sort_order" class="label">Sort Order</label>
						<input type="number" id="sort_order" bind:value={sortOrder} class="input" min="0" />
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
						Save as draft (won't be visible publicly)
					</label>
				</div>

				<div>
					<span id="admin-tags-label" class="label">Admin Tags</span>
					<AdminTagSelector bind:selectedIds={adminTagIds} labelledBy="admin-tags-label" />
					<p class="text-xs text-gray-500 mt-1">
						Tags are for admin organization only (not shown publicly)
					</p>
				</div>
			</div>

			<div class="flex justify-end gap-3">
				<button type="button" class="btn btn-secondary" onclick={closeForm}>Cancel</button>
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
					{editingItem ? 'Update Content' : 'Create Content'}
				</button>
			</div>
		</form>
	{:else if !$listLoad.loaded}
		<!-- ListLoadStatus above owns the unavailable state. -->
	{:else if items.length === 0}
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
					d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
				></path>
			</svg>
			<h3 class="text-lg font-medium text-gray-900 dark:text-white mb-2">No custom content yet</h3>
			<p class="text-gray-500 dark:text-gray-400 mb-4">
				Create custom sections for your facets with flexible content.
			</p>
			<button class="btn btn-primary" onclick={openNewForm}> Create your first content </button>
		</div>
	{:else if filteredItems.length === 0}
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
				No content matches your filters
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
			<!-- Items List -->
			<div class="space-y-4">
				{#each filteredItems as item (item.id)}
					<div
						class="card p-4 hover:shadow-md transition-shadow {selectMode &&
						selectedIds.has(item.id)
							? 'ring-2 ring-primary-500'
							: ''}"
					>
						<div class="flex items-start gap-4">
							{#if selectMode}
								<input
									type="checkbox"
									aria-label={$t('admin.bulk_actions.select_item', {
										values: { item: item.title }
									})}
									checked={selectedIds.has(item.id)}
									onchange={() => toggleSelect(item.id)}
									class="mt-1 w-5 h-5 text-primary-600 rounded border-gray-300"
								/>
							{/if}

							{#if item.cover_image}
								<img
									src={getFileUrl(
										{ id: item.id, collectionName: 'custom_content' },
										item.cover_image
									)}
									alt={item.title}
									class="w-16 h-16 object-cover rounded shrink-0"
								/>
							{/if}

							<div class="flex-1 min-w-0">
								<div class="flex items-center gap-2 mb-1">
									<h3 class="text-lg font-medium text-gray-900 dark:text-white truncate">
										{item.title}
									</h3>
									{#if item.is_draft}
										<span
											class="px-2 py-0.5 text-xs font-medium bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200 rounded"
										>
											Draft
										</span>
									{:else}
										<span
											class="px-2 py-0.5 text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200 rounded"
										>
											Published
										</span>
									{/if}
									<span
										class="px-2 py-0.5 text-xs bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-400 rounded capitalize"
									>
										{item.visibility}
									</span>
								</div>

								{#if item.content}
									<p class="text-sm text-gray-600 dark:text-gray-400 mb-2 line-clamp-2">
										{item.content.replace(/[#*_`]/g, '').slice(0, 150)}...
									</p>
								{/if}

								{#if item.expand?.admin_tags?.length}
									<div class="flex flex-wrap gap-1 mb-2">
										{#each item.expand.admin_tags as tag}
											<AdminTagBadge name={tag.name} color={tag.color} />
										{/each}
									</div>
								{/if}

								{#if memberships[item.id]?.length}
									<div class="flex flex-wrap gap-1 mb-2">
										{#each memberships[item.id].slice(0, 3) as viewRef}
											<a
												href={`/admin/views/${viewRef.id}`}
												target="_blank"
												class="px-2 py-0.5 text-xs rounded bg-gray-100 dark:bg-gray-800 text-gray-700 dark:text-gray-200 hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors"
												title={`Open view: ${viewRef.name}`}
											>
												{viewRef.slug || viewRef.name}
											</a>
										{/each}
										{#if memberships[item.id].length > 3}
											<span class="px-2 py-0.5 text-xs text-gray-500 dark:text-gray-400">
												+{memberships[item.id].length - 3}
											</span>
										{/if}
									</div>
								{:else if $listLoad.membershipsKnown}
									<p class="text-xs text-gray-500 dark:text-gray-400 mb-2">Not in any view</p>
								{/if}
							</div>

							<div class="flex items-center gap-2 shrink-0">
								<button
									class="btn btn-ghost btn-sm"
									title={item.is_draft ? 'Publish' : 'Set as Draft'}
									onclick={() => togglePublish(item)}
								>
									{#if item.is_draft}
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
									class="btn btn-ghost btn-sm"
									title="Edit"
									onclick={() => openEditForm(item)}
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
									class="btn btn-danger-ghost btn-sm"
									title="Delete"
									onclick={() => deleteItem(item)}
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
				{/each}
			</div>
		</fieldset>
	{/if}
</div>
