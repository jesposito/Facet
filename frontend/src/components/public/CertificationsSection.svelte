<script lang="ts">
	import { t } from 'svelte-i18n';
	import type { Certification } from '$lib/pocketbase';
	import { formatCalendarDate } from '$lib/utils';

	interface Props {
		items: Certification[];
		layout?: string;
	}

	let { items, layout = 'grouped' }: Props = $props();

	function groupByIssuer(certs: Certification[]): Map<string, Certification[]> {
		const groups = new Map<string, Certification[]>();
		for (const cert of certs) {
			const issuerKey = cert.issuer || 'Other';
			if (!groups.has(issuerKey)) {
				groups.set(issuerKey, []);
			}
			groups.get(issuerKey)!.push(cert);
		}
		return groups;
	}

	function isExpired(cert: Certification): boolean {
		if (!cert.expiry_date) return false;
		return new Date(cert.expiry_date) < new Date();
	}

	function expiresSoon(cert: Certification): boolean {
		if (!cert.expiry_date) return false;
		const expiry = new Date(cert.expiry_date);
		const now = new Date();
		const thirtyDaysFromNow = new Date(now.getTime() + 30 * 24 * 60 * 60 * 1000);
		return expiry > now && expiry <= thirtyDaysFromNow;
	}

	let groupedCertifications = $derived(groupByIssuer(items));
	let sortedByDate = $derived(
		[...items].sort((a, b) => {
			const dateA = a.issue_date ? new Date(a.issue_date).getTime() : 0;
			const dateB = b.issue_date ? new Date(b.issue_date).getTime() : 0;
			return dateB - dateA;
		})
	);
</script>

<section id="certifications" class="mb-16">
	<h2 class="section-title section-heading">{$t('public.sections.certifications')}</h2>
	<hr class="divider-editorial section-divider" aria-hidden="true" />

	{#if layout === 'timeline'}
		<div class="relative">
			<div class="absolute left-4 top-0 bottom-0 w-0.5 bg-gray-200 dark:bg-gray-700"></div>

			<div class="space-y-6 pl-12">
				{#each sortedByDate as cert (cert.id)}
					<article class="relative animate-fade-in">
						<div
							class="absolute -left-12 w-8 h-8 bg-primary-600 rounded-full flex items-center justify-center z-10"
						>
							<svg class="w-4 h-4 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									stroke-width="2"
									d="M9 12l2 2 4-4M7.835 4.697a3.42 3.42 0 001.946-.806 3.42 3.42 0 014.438 0 3.42 3.42 0 001.946.806 3.42 3.42 0 013.138 3.138 3.42 3.42 0 00.806 1.946 3.42 3.42 0 010 4.438 3.42 3.42 0 00-.806 1.946 3.42 3.42 0 01-3.138 3.138 3.42 3.42 0 00-1.946.806 3.42 3.42 0 01-4.438 0 3.42 3.42 0 00-1.946-.806 3.42 3.42 0 01-3.138-3.138 3.42 3.42 0 00-.806-1.946 3.42 3.42 0 010-4.438 3.42 3.42 0 00.806-1.946 3.42 3.42 0 013.138-3.138z"
								/>
							</svg>
						</div>

						<div>
							<div class="flex items-start justify-between gap-2">
								<h3 class="text-lg font-semibold text-gray-900 dark:text-white">{cert.name}</h3>
								{#if isExpired(cert)}
									<span
										class="px-2 py-0.5 text-xs bg-red-100 dark:bg-red-900/50 text-red-700 dark:text-red-300 rounded flex-shrink-0"
									>
										{$t('public.certifications.expired')}
									</span>
								{:else if expiresSoon(cert)}
									<span
										class="px-2 py-0.5 text-xs bg-amber-100 dark:bg-amber-900/50 text-amber-700 dark:text-amber-300 rounded flex-shrink-0"
									>
										{$t('public.certifications.expiring_soon')}
									</span>
								{/if}
							</div>
							<p class="text-primary-600 dark:text-primary-400">
								{cert.issuer || $t('public.certifications.unknown_issuer')}
							</p>
							<p class="text-sm text-gray-600 dark:text-gray-300 mt-1">
								{#if cert.issue_date}
									{$t('public.certifications.issued')}
									{formatCalendarDate(cert.issue_date, { month: 'short', year: 'numeric' })}
								{/if}
								{#if cert.expiry_date}
									<span class="text-gray-400 dark:text-gray-500"> · </span>
									<span
										class:text-red-600={isExpired(cert)}
										class:dark:text-red-400={isExpired(cert)}
									>
										{isExpired(cert)
											? $t('public.certifications.expired')
											: $t('public.certifications.expires')}
										{formatCalendarDate(cert.expiry_date, { month: 'short', year: 'numeric' })}
									</span>
								{/if}
							</p>
							{#if cert.credential_url}
								<a
									href={cert.credential_url}
									target="_blank"
									rel="noopener noreferrer"
									class="mt-2 inline-flex items-center gap-1.5 text-sm font-medium text-primary-600 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300"
								>
									<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
										<path
											stroke-linecap="round"
											stroke-linejoin="round"
											stroke-width="2"
											d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
										/>
									</svg>
									{$t('public.certifications.verify')}
								</a>
							{/if}
						</div>
					</article>
				{/each}
			</div>
		</div>
	{:else if layout === 'grid'}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
			{#each items as cert (cert.id)}
				<article class="card p-5 animate-fade-in">
					<div class="flex items-start gap-3">
						<div class="flex-shrink-0">
							<div
								class="w-10 h-10 rounded-full bg-gradient-to-br from-primary-500 to-primary-700 flex items-center justify-center"
							>
								<svg
									class="w-5 h-5 text-white"
									fill="none"
									viewBox="0 0 24 24"
									stroke="currentColor"
								>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M9 12l2 2 4-4M7.835 4.697a3.42 3.42 0 001.946-.806 3.42 3.42 0 014.438 0 3.42 3.42 0 001.946.806 3.42 3.42 0 013.138 3.138 3.42 3.42 0 00.806 1.946 3.42 3.42 0 010 4.438 3.42 3.42 0 00-.806 1.946 3.42 3.42 0 01-3.138 3.138 3.42 3.42 0 00-1.946.806 3.42 3.42 0 01-4.438 0 3.42 3.42 0 00-1.946-.806 3.42 3.42 0 01-3.138-3.138 3.42 3.42 0 00-.806-1.946 3.42 3.42 0 010-4.438 3.42 3.42 0 00.806-1.946 3.42 3.42 0 013.138-3.138z"
									/>
								</svg>
							</div>
						</div>
						<div class="flex-1 min-w-0">
							<div class="flex items-start justify-between gap-2">
								<h3 class="font-semibold text-gray-900 dark:text-white truncate">{cert.name}</h3>
								{#if isExpired(cert)}
									<span
										class="px-2 py-0.5 text-xs bg-red-100 dark:bg-red-900/50 text-red-700 dark:text-red-300 rounded flex-shrink-0"
									>
										{$t('public.certifications.expired')}
									</span>
								{/if}
							</div>
							<p class="text-sm text-gray-600 dark:text-gray-400">
								{cert.issuer || $t('public.certifications.unknown')}
							</p>
							{#if cert.issue_date}
								<p class="text-xs text-gray-600 dark:text-gray-300 mt-1">
									{formatCalendarDate(cert.issue_date, { month: 'short', year: 'numeric' })}
								</p>
							{/if}
						</div>
					</div>
				</article>
			{/each}
		</div>
	{:else}
		<div class="space-y-8">
			{#each [...groupedCertifications] as [issuerName, certs] (issuerName)}
				<div class="animate-fade-in">
					<h3 class="text-lg font-semibold text-gray-700 dark:text-gray-300 mb-4">{issuerName}</h3>
					<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
						{#each certs as cert (cert.id)}
							<article class="card p-5 flex gap-4">
								<div class="flex-shrink-0">
									<div
										class="w-12 h-12 rounded-full bg-gradient-to-br from-primary-500 to-primary-700 flex items-center justify-center"
									>
										<svg
											class="w-6 h-6 text-white"
											fill="none"
											viewBox="0 0 24 24"
											stroke="currentColor"
										>
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M9 12l2 2 4-4M7.835 4.697a3.42 3.42 0 001.946-.806 3.42 3.42 0 014.438 0 3.42 3.42 0 001.946.806 3.42 3.42 0 013.138 3.138 3.42 3.42 0 00.806 1.946 3.42 3.42 0 010 4.438 3.42 3.42 0 00-.806 1.946 3.42 3.42 0 01-3.138 3.138 3.42 3.42 0 00-1.946.806 3.42 3.42 0 01-4.438 0 3.42 3.42 0 00-1.946-.806 3.42 3.42 0 01-3.138-3.138 3.42 3.42 0 00-.806-1.946 3.42 3.42 0 010-4.438 3.42 3.42 0 00.806-1.946 3.42 3.42 0 013.138-3.138z"
											/>
										</svg>
									</div>
								</div>
								<div class="flex-1 min-w-0">
									<div class="flex items-start justify-between gap-2">
										<h4 class="font-semibold text-gray-900 dark:text-white">{cert.name}</h4>
										{#if isExpired(cert)}
											<span
												class="px-2 py-0.5 text-xs bg-red-100 dark:bg-red-900/50 text-red-700 dark:text-red-300 rounded flex-shrink-0"
											>
												{$t('public.certifications.expired')}
											</span>
										{:else if expiresSoon(cert)}
											<span
												class="px-2 py-0.5 text-xs bg-amber-100 dark:bg-amber-900/50 text-amber-700 dark:text-amber-300 rounded flex-shrink-0"
											>
												{$t('public.certifications.expiring_soon')}
											</span>
										{/if}
									</div>
									<div class="mt-1 text-sm text-gray-600 dark:text-gray-400">
										{#if cert.issue_date}
											<span>
												{$t('public.certifications.issued')}
												{formatCalendarDate(cert.issue_date, {
													month: 'short',
													year: 'numeric'
												})}
											</span>
										{/if}
										{#if cert.expiry_date}
											<span class="text-gray-400 dark:text-gray-500"> - </span>
											<span
												class:text-red-600={isExpired(cert)}
												class:dark:text-red-400={isExpired(cert)}
											>
												{isExpired(cert)
													? $t('public.certifications.expired')
													: $t('public.certifications.expires')}
												{formatCalendarDate(cert.expiry_date, { month: 'short', year: 'numeric' })}
											</span>
										{:else if cert.issue_date}
											<span class="text-gray-400 dark:text-gray-500"> - </span>
											<span class="text-green-700 dark:text-green-300">
												{$t('public.certifications.no_expiration')}
											</span>
										{/if}
									</div>
									{#if cert.credential_id}
										<div class="mt-1 text-xs text-gray-600 dark:text-gray-300">
											{$t('public.certifications.credential_id')}: {cert.credential_id}
										</div>
									{/if}
									{#if cert.credential_url}
										<a
											href={cert.credential_url}
											target="_blank"
											rel="noopener noreferrer"
											class="mt-2 inline-flex items-center gap-1.5 text-sm font-medium text-primary-600 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300"
										>
											<svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
												<path
													stroke-linecap="round"
													stroke-linejoin="round"
													stroke-width="2"
													d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
												/>
											</svg>
											{$t('public.certifications.verify_credential')}
										</a>
									{/if}
								</div>
							</article>
						{/each}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</section>

<style>
	/* Soft Premium only: editorial serif heading + divider. Classic untouched. */
	:global([data-design='soft-premium']) .section-heading {
		font-family: var(--font-accent);
		font-style: italic;
	}
	.section-divider {
		display: none;
	}
	:global([data-design='soft-premium']) .section-divider {
		display: block;
		margin-top: -1rem;
		margin-bottom: 1.5rem;
	}
</style>
