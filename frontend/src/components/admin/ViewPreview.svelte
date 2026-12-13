<script lang="ts">
	/**
	 * ViewPreview.svelte
	 *
	 * Live preview component for the view editor. Renders a scaled-down version
	 * of the public view using the same section components.
	 *
	 * Features:
	 * - Reuses public section components for consistency
	 * - Applies item overrides from editor state
	 * - Filters items based on selection
	 * - Respects section order and layouts
	 * - Scaled-down for side-by-side editing
	 * - Desktop/Mobile preview mode toggle (Phase 6.2.2)
	 */
	import type { ComponentProps } from 'svelte';
	import type { Profile, ItemConfig } from '$lib/pocketbase';
	import type { ItemSelection } from '$lib/pocketbase';
	import { resolveSectionItems } from '$lib/facet-content';
	import ProfileHero from '$components/public/ProfileHero.svelte';
	import ExperienceSection from '$components/public/ExperienceSection.svelte';
	import ProjectsSection from '$components/public/ProjectsSection.svelte';
	import EducationSection from '$components/public/EducationSection.svelte';
	import CertificationsSection from '$components/public/CertificationsSection.svelte';
	import AwardsSection from '$components/public/AwardsSection.svelte';
	import SkillsSection from '$components/public/SkillsSection.svelte';
	import PostsSection from '$components/public/PostsSection.svelte';
	import TalksSection from '$components/public/TalksSection.svelte';
	import TestimonialsSection from '$components/public/TestimonialsSection.svelte';
	import ContactMethodsList from '$components/public/ContactMethodsList.svelte';
	import CustomContentSection from '$components/public/CustomContentSection.svelte';
	import { ACCENT_COLORS, type AccentColor, hexToRgbChannels } from '$lib/colors';
	import { t } from 'svelte-i18n';

	// Helper to check if a section key is for custom content
	function isCustomSection(sectionKey: string): boolean {
		return sectionKey.startsWith('custom:');
	}

	// Helper to get custom content ID from section key
	function getCustomContentId(sectionKey: string): string {
		return sectionKey.replace('custom:', '');
	}

	// A layout these sections don't know falls back to the public page's default.
	function testimonialLayout(layout: string): 'wall' | 'carousel' | 'featured' {
		return layout === 'carousel' || layout === 'featured' ? layout : 'wall';
	}

	function contactLayout(layout: string): 'vertical' | 'horizontal' | 'grid' {
		return layout === 'horizontal' || layout === 'grid' ? layout : 'vertical';
	}

	interface Props {
		// Props from parent editor
		profile?: Profile | null;
		accentColor?: AccentColor | null; // View-specific accent color
		heroLayout?: string | null; // View hero layout (null = inherit from profile)
		heroHeadline?: string;
		heroSummary?: string;
		ctaText?: string;
		ctaUrl?: string;
		previewMode?: 'desktop' | 'mobile'; // Phase 6.2.2: Desktop or mobile preview
		viewId?: string; // Empty while the Facet is still being created
		// Both editors opt selected private items into this view when they save.
		privateSelectionPublishes?: boolean;
		sections?: Record<
			string,
			{
				enabled: boolean;
				items: string[];
				itemSelection?: ItemSelection;
				list?: string;
				featuredId?: string;
				layout: string;
				width?: 'full' | 'half' | 'third';
				itemConfig: Record<string, ItemConfig>;
				categoryOrder?: string[];
				disabledCategories?: string[];
				categoryDisplayModes?: Record<string, string>;
			}
		>;
		// Section order from drag-drop
		sectionOrder?: Array<{ id: string; key: string }>;
		// Raw section data (all items)
		sectionItems?: Record<
			string,
			Array<{
				id: string;
				label: string;
				visibility: string;
				is_draft?: boolean;
				data: Record<string, unknown>;
			}>
		>;
		// Custom content items for preview
		customContentItems?: Array<{
			id: string;
			title: string;
			is_draft: boolean;
			visibility: 'public' | 'unlisted' | 'private';
			view_visibility?: Record<string, boolean>;
			sort_order?: number;
			content?: string;
			cover_image_url?: string;
			media_urls?: string[];
		}>;
	}

	let {
		profile = null,
		accentColor = null,
		heroLayout = null,
		heroHeadline = '',
		heroSummary = '',
		ctaText = '',
		ctaUrl = '',
		previewMode = 'desktop',
		viewId = '',
		privateSelectionPublishes = false,
		sections = {},
		sectionOrder = [],
		sectionItems = {},
		customContentItems = []
	}: Props = $props();

	function computeAllSections(sectionsConfig: typeof sections, items: typeof sectionItems) {
		const result: Record<
			string,
			{
				data: unknown[];
				layout: string;
				width: string;
				widthClass: string;
				visible: boolean;
				categoryOrder?: string[];
				disabledCategories?: string[];
				categoryDisplayModes?: Record<string, string>;
			}
		> = {};

		for (const key of Object.keys(sectionsConfig)) {
			const config = sectionsConfig[key];
			const sectionItems = items[key] || [];
			const layout = config?.layout || 'default';
			const width = config?.width || 'full';

			let widthClass = 'preview-section section-full';
			if (width === 'half') widthClass = 'preview-section section-half';
			else if (width === 'third') widthClass = 'preview-section section-third';

			let data: unknown[] = [];
			if (config?.enabled && sectionItems.length > 0) {
				const orderedItems = resolveSectionItems(
					key,
					config,
					sectionItems,
					viewId,
					privateSelectionPublishes
				);

				// Apply overrides to items
				data = orderedItems.map((item) => {
					const itemConfig = config.itemConfig?.[item.id];
					const overrides = itemConfig?.overrides || {};

					// Deep clone and apply overrides
					const transformedData = { ...item.data };
					for (const [field, value] of Object.entries(overrides)) {
						if (value !== undefined && value !== null && value !== '') {
							transformedData[field] = value;
						}
					}
					// The API sends a URL here; the raw record only holds the filename.
					if (key === 'testimonials' && item.data.author_photo) {
						transformedData.author_photo = `/api/files/testimonials/${item.id}/${item.data.author_photo}`;
					}

					return transformedData;
				});
			}

			result[key] = {
				data,
				layout,
				width,
				widthClass,
				visible: config?.enabled && data.length > 0,
				categoryOrder: config?.categoryOrder,
				disabledCategories: config?.disabledCategories,
				categoryDisplayModes: config?.categoryDisplayModes
			};
		}

		return result;
	}

	// Same rule the backend applies to a custom section's single item.
	function isCustomItemVisible(item?: (typeof customContentItems)[number]) {
		if (!item || item.is_draft) return false;
		return item.visibility !== 'private' || item.view_visibility?.[viewId] === true;
	}

	// Build a map for quick custom content lookup by ID
	let customContentMap = $derived(new Map(customContentItems.map((item) => [item.id, item])));

	// Compute effective profile with hero overrides
	let effectiveProfile = $derived(
		profile
			? {
					...profile,
					headline: heroHeadline || profile.headline,
					summary: heroSummary || profile.summary
				}
			: null
	);

	// Effective hero layout (view override > profile default > standard) and the
	// rail flag that drives the 2-col grid in the mini-preview.
	let effectiveHeroLayout = $derived(
		(heroLayout || (profile as Profile | null)?.hero_layout || 'standard') as
			'standard' | 'centered' | 'split' | 'minimal' | 'stacked' | 'rail'
	);
	let useRailLayout = $derived(effectiveHeroLayout === 'rail');
	// Reactive computation of all section data - ensures updates when props change
	let computedSections = $derived(computeAllSections(sections, sectionItems));
	// Reactive count of visible sections for empty state check (includes custom content)
	let visibleSectionCount = $derived(
		sectionOrder.filter((s) => {
			// For regular sections, check computedSections
			if (!isCustomSection(s.key)) {
				return computedSections[s.key]?.visible;
			}
			// For custom sections, check if enabled and item exists and not draft
			const customId = getCustomContentId(s.key);
			const customItem = customContentMap.get(customId);
			return sections[s.key]?.enabled && isCustomItemVisible(customItem);
		}).length
	);
	// Compute effective accent color (view override or profile default)
	let effectiveAccentColor = $derived(
		accentColor || (profile?.accent_color as AccentColor) || null
	);
	// Generate inline styles for accent color preview
	let accentStyles = $derived(
		effectiveAccentColor
			? (() => {
					const color = ACCENT_COLORS[effectiveAccentColor];
					if (!color) return '';
					const s = color.scale;
					return `
			--color-primary-50: ${s[50]};
			--color-primary-100: ${s[100]};
			--color-primary-200: ${s[200]};
			--color-primary-300: ${s[300]};
			--color-primary-400: ${s[400]};
			--color-primary-500: ${s[500]};
			--color-primary-600: ${s[600]};
			--color-primary-700: ${s[700]};
			--color-primary-800: ${s[800]};
			--color-primary-900: ${s[900]};
			--color-primary-950: ${s[950]};
			--color-primary-50-rgb: ${hexToRgbChannels(s[50])};
			--color-primary-100-rgb: ${hexToRgbChannels(s[100])};
			--color-primary-200-rgb: ${hexToRgbChannels(s[200])};
			--color-primary-300-rgb: ${hexToRgbChannels(s[300])};
			--color-primary-400-rgb: ${hexToRgbChannels(s[400])};
			--color-primary-500-rgb: ${hexToRgbChannels(s[500])};
			--color-primary-600-rgb: ${hexToRgbChannels(s[600])};
			--color-primary-700-rgb: ${hexToRgbChannels(s[700])};
			--color-primary-800-rgb: ${hexToRgbChannels(s[800])};
			--color-primary-900-rgb: ${hexToRgbChannels(s[900])};
			--color-primary-950-rgb: ${hexToRgbChannels(s[950])};
		`;
				})()
			: ''
	);
</script>

<div class="preview-container" class:preview-mobile={previewMode === 'mobile'} style={accentStyles}>
	<!-- Rail layout: 2-col grid wraps the hero (col 1) + CTA/content (col 2)
	     so the rail sidebar previews correctly. Other layouts fall back to
	     display:contents (no structural change). -->
	<div class={useRailLayout ? 'preview-rail-grid' : 'contents'}>
		<!-- Mini Hero -->
		{#if effectiveProfile}
			<div class="preview-hero">
				<ProfileHero profile={effectiveProfile} layout={effectiveHeroLayout} />
			</div>
		{:else}
			<div class="preview-hero-placeholder">
				<div class="flex flex-col items-center justify-center py-8 text-gray-400">
					<svg
						class="w-12 h-12 mb-2"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor"
						aria-hidden="true"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="1.5"
							d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
						/>
					</svg>
					<span class="text-sm">{$t('admin.view_editor.preview.no_profile')}</span>
				</div>
			</div>
		{/if}

		<div class={useRailLayout ? 'min-w-0' : 'contents'}>
			<!-- CTA Banner Preview -->
			{#if ctaText && ctaUrl}
				<div class="bg-primary-700 text-white py-2 px-4">
					<div class="flex items-center justify-between text-sm">
						<span class="font-medium truncate">{ctaText}</span>
						<span class="px-2 py-0.5 bg-black/20 rounded text-xs">CTA</span>
					</div>
				</div>
			{/if}

			<!-- Sections Preview (with grid layout for Phase 6.3) -->
			<div class="preview-content">
				<div class="preview-sections-grid">
					{#each sectionOrder as { key: sectionKey } (sectionKey)}
						{@const computed = computedSections[sectionKey]}
						{#if sectionKey === 'experience' && computed?.visible}
							<div class={computed.widthClass}>
								<ExperienceSection
									items={computed.data as ComponentProps<typeof ExperienceSection>['items']}
									layout={computed.layout}
								/>
							</div>
						{:else if sectionKey === 'projects' && computed?.visible}
							<div class={computed.widthClass}>
								<ProjectsSection
									items={computed.data as ComponentProps<typeof ProjectsSection>['items']}
									layout={computed.layout}
								/>
							</div>
						{:else if sectionKey === 'education' && computed?.visible}
							<div class={computed.widthClass}>
								<EducationSection
									items={computed.data as ComponentProps<typeof EducationSection>['items']}
									layout={computed.layout}
								/>
							</div>
						{:else if sectionKey === 'certifications' && computed?.visible}
							<div class={computed.widthClass}>
								<CertificationsSection
									items={computed.data as ComponentProps<typeof CertificationsSection>['items']}
									layout={computed.layout}
								/>
							</div>
						{:else if sectionKey === 'awards' && computed?.visible}
							<div class={computed.widthClass}>
								<AwardsSection
									items={computed.data as ComponentProps<typeof AwardsSection>['items']}
									layout={computed.layout}
								/>
							</div>
						{:else if sectionKey === 'skills' && computed?.visible}
							<div class={computed.widthClass}>
								<SkillsSection
									items={computed.data as ComponentProps<typeof SkillsSection>['items']}
									layout={computed.layout}
									categoryOrder={computed.categoryOrder}
									disabledCategories={computed.disabledCategories}
									categoryDisplayModes={computed.categoryDisplayModes}
								/>
							</div>
						{:else if sectionKey === 'posts' && computed?.visible}
							<div class={computed.widthClass}>
								<PostsSection
									items={computed.data as ComponentProps<typeof PostsSection>['items']}
									layout={computed.layout}
								/>
							</div>
						{:else if sectionKey === 'talks' && computed?.visible}
							<div class={computed.widthClass}>
								<TalksSection
									items={computed.data as ComponentProps<typeof TalksSection>['items']}
									layout={computed.layout}
								/>
							</div>
						{:else if sectionKey === 'testimonials' && computed?.visible}
							<div class={computed.widthClass}>
								<TestimonialsSection
									items={computed.data as ComponentProps<typeof TestimonialsSection>['items']}
									layout={testimonialLayout(computed.layout)}
									featuredId={sections.testimonials?.featuredId}
								/>
							</div>
						{:else if sectionKey === 'contacts' && computed?.visible}
							<div class={computed.widthClass}>
								<ContactMethodsList
									contacts={computed.data as ComponentProps<typeof ContactMethodsList>['contacts']}
									{viewId}
									layout={contactLayout(computed.layout)}
								/>
							</div>
						{:else if isCustomSection(sectionKey) && sections[sectionKey]?.enabled}
							{@const customId = getCustomContentId(sectionKey)}
							{@const customItem = customContentMap.get(customId)}
							{#if customItem && isCustomItemVisible(customItem)}
								<div
									class="preview-section {sections[sectionKey]?.width === 'half'
										? 'section-half'
										: sections[sectionKey]?.width === 'third'
											? 'section-third'
											: 'section-full'}"
								>
									<CustomContentSection
										item={{
											...customItem,
											visibility: customItem.visibility as 'public' | 'unlisted' | 'private',
											sort_order: customItem.sort_order ?? 0
										}}
										layout={sections[sectionKey]?.layout || 'default'}
									/>
								</div>
							{/if}
						{/if}
					{/each}
				</div>

				{#if visibleSectionCount === 0}
					<div class="flex flex-col items-center justify-center py-12 text-gray-400">
						<svg
							class="w-12 h-12 mb-2"
							fill="none"
							viewBox="0 0 24 24"
							stroke="currentColor"
							aria-hidden="true"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="1.5"
								d="M4 6h16M4 10h16M4 14h16M4 18h16"
							/>
						</svg>
						<span class="text-sm">{$t('admin.view_editor.preview.no_sections')}</span>
						<span class="text-xs mt-1">{$t('admin.view_editor.preview.enable_hint')}</span>
					</div>
				{/if}
			</div>
		</div>
		<!-- /content column (rail col 2) -->
	</div>
	<!-- /rail grid wrapper -->
</div>

<style>
	.preview-rail-grid {
		display: grid;
		grid-template-columns: minmax(120px, 200px) minmax(0, 1fr);
		align-items: start;
	}

	.preview-container {
		background: var(--color-bg-primary, white);
		border-radius: 0.5rem;
		overflow: hidden;
		box-shadow: 0 1px 3px 0 rgb(0 0 0 / 0.1);
		max-height: calc(100dvh - 200px);
		overflow-y: auto;
		transition: max-width 0.2s ease-in-out;
	}

	/* Phase 6.2.2: Mobile preview mode */
	.preview-container.preview-mobile {
		max-width: 375px;
		margin-left: auto;
		margin-right: auto;
		border: 2px solid rgb(107 114 128); /* gray-500 */
		border-radius: 1.5rem;
		padding-top: 1rem;
		padding-bottom: 0.5rem;
	}

	/* Phone notch simulation for mobile preview */
	.preview-container.preview-mobile::before {
		content: '';
		display: block;
		width: 120px;
		height: 24px;
		margin: 0 auto 0.5rem;
		background: rgb(17 24 39);
		border-radius: 12px;
	}

	:global(.dark) .preview-container {
		background: rgb(17 24 39);
	}

	:global(.dark) .preview-container.preview-mobile {
		border-color: rgb(75 85 99); /* gray-600 */
	}

	:global(.dark) .preview-container.preview-mobile::before {
		background: rgb(31 41 55);
	}

	/* Scale down the hero for preview */
	.preview-hero {
		transform-origin: top left;
	}

	.preview-hero :global(header) {
		padding-top: 2rem;
		padding-bottom: 2rem;
	}

	.preview-hero :global(.py-16) {
		padding-top: 2rem;
		padding-bottom: 2rem;
	}

	.preview-hero :global(.sm\:py-24) {
		padding-top: 2rem;
		padding-bottom: 2rem;
	}

	.preview-hero :global(h1) {
		font-size: 1.5rem;
		line-height: 1.2;
	}

	.preview-hero :global(.sm\:text-4xl),
	.preview-hero :global(.lg\:text-5xl) {
		font-size: 1.5rem;
	}

	.preview-hero :global(.text-xl),
	.preview-hero :global(.sm\:text-2xl) {
		font-size: 1rem;
	}

	.preview-hero :global(.w-32),
	.preview-hero :global(.sm\:w-40) {
		width: 4rem;
		height: 4rem;
	}

	.preview-hero :global(.h-32),
	.preview-hero :global(.sm\:h-40) {
		width: 4rem;
		height: 4rem;
	}

	.preview-hero :global(.prose) {
		font-size: 0.875rem;
	}

	.preview-hero-placeholder {
		background: linear-gradient(to bottom right, rgb(17 24 39), rgb(31 41 55));
		color: rgb(156 163 175);
	}

	.preview-content {
		padding: 1rem;
	}

	/* Grid layout for section widths (Phase 6.3) */
	.preview-sections-grid {
		display: grid;
		grid-template-columns: repeat(6, 1fr);
		gap: 0.75rem;
	}

	/* Full width: spans all 6 columns */
	.section-full {
		grid-column: span 6;
	}

	/* Half width: spans 3 columns (50%) */
	.section-half {
		grid-column: span 3;
	}

	/* Third width: spans 2 columns (33%) */
	.section-third {
		grid-column: span 2;
	}

	/* Phase 6.2.2: Mobile preview forces all sections to full width */
	.preview-mobile .section-half,
	.preview-mobile .section-third {
		grid-column: span 6;
	}

	/* Mobile preview: single-column grid layout */
	.preview-mobile .preview-sections-grid {
		grid-template-columns: 1fr;
	}

	.preview-mobile .section-full,
	.preview-mobile .section-half,
	.preview-mobile .section-third {
		grid-column: span 1;
	}

	/* Scale down sections for preview */
	.preview-section {
		margin-bottom: 0;
	}

	.preview-section :global(section) {
		margin-bottom: 0;
	}

	.preview-section :global(.section-title) {
		font-size: 1rem;
		margin-bottom: 0.75rem;
	}

	.preview-section :global(.card) {
		padding: 0.75rem;
	}

	.preview-section :global(h3) {
		font-size: 0.875rem;
	}

	.preview-section :global(p),
	.preview-section :global(span),
	.preview-section :global(li) {
		font-size: 0.75rem;
	}

	.preview-section :global(.space-y-8) {
		gap: 0.75rem;
	}

	.preview-section :global(.gap-4) {
		gap: 0.5rem;
	}

	.preview-section :global(.gap-6) {
		gap: 0.5rem;
	}

	/* Grid layouts */
	.preview-section :global(.grid-cols-3) {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}

	.preview-section :global(.grid-cols-2) {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
</style>
