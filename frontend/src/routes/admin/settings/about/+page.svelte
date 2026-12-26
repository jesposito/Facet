<script lang="ts">
	import { onMount } from 'svelte';
	import { t } from 'svelte-i18n';
	import { brandName } from '$lib/stores/plan';
	import { pb } from '$lib/pocketbase';
	import { parseMarkdown } from '$lib/utils';
	import {
		latestVersion,
		newVersionAvailable,
		isCheckingVersion,
		checkForNewVersion,
		forceVersionCheck
	} from '$lib/stores/version';

	// App version from Vite config
	const appVersion = __APP_VERSION__;

	// Backup state
	interface BackupEntry {
		filename: string;
		size: number;
		created: string;
	}
	let backupLoading = $state(true);
	let backupRunning = $state(false);
	let lastBackup: BackupEntry | null = $state(null);
	let allBackups: BackupEntry[] = $state([]);
	let backupCount = $state(0);
	let backupDir = $state('');
	let showBackupList = $state(false);
	// Status load outcome: statusLoaded stays true after the first good load so a
	// later failed refresh keeps showing the last known list instead of zeroes.
	let backupStatusLoaded = $state(false);
	let backupStatusError = $state(false);
	// Feedback for the manual "Back up now" action. Messages are always our own
	// translated text; server error bodies can carry internal details.
	type BackupFeedback = 'success' | 'retention_warning' | 'busy' | 'failed' | null;
	let backupFeedback: BackupFeedback = $state(null);

	// Restore state
	let restoreTarget: BackupEntry | null = $state(null);
	let restoreInProgress = $state(false);
	let restoreError = $state('');

	// Changelog state
	interface ChangelogEntry {
		version: string;
		date: string;
		bugs: string[];
		features: string[];
		other: string[];
		upgradeNotes: string[];
		prLinks: string;
	}
	let allChangelogEntries: ChangelogEntry[] = $state([]);
	let visibleChangelogCount = $state(3);
	let changelogLoading = $state(true);

	// Derived: visible changelog entries
	let changelogEntries = $derived(allChangelogEntries.slice(0, visibleChangelogCount));
	let hasMoreChangelog = $derived(visibleChangelogCount < allChangelogEntries.length);

	function showMoreChangelog() {
		visibleChangelogCount += 3;
	}

	onMount(async () => {
		await Promise.all([loadChangelog(), loadBackupStatus()]);
		checkForNewVersion();
	});

	async function loadBackupStatus() {
		try {
			const response = await fetch('/api/admin/backup/status', {
				headers: pb.authStore.isValid ? { Authorization: `Bearer ${pb.authStore.token}` } : {}
			});
			if (!response.ok) {
				throw new Error(`Backup status request failed (${response.status})`);
			}
			const data = await response.json();
			lastBackup = data.last_backup;
			allBackups = data.backups || [];
			backupCount = data.total_count;
			backupDir = data.backup_dir;
			backupStatusLoaded = true;
			backupStatusError = false;
		} catch (err) {
			console.error('Failed to load backup status:', err);
			backupStatusError = true;
		} finally {
			backupLoading = false;
		}
	}

	async function retryBackupStatus() {
		if (backupLoading) return;
		backupLoading = true;
		await loadBackupStatus();
	}

	async function performRestore() {
		if (!restoreTarget) return;
		restoreInProgress = true;
		restoreError = '';

		try {
			const response = await fetch('/api/admin/backup/restore', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					...(pb.authStore.isValid ? { Authorization: `Bearer ${pb.authStore.token}` } : {})
				},
				body: JSON.stringify({ filename: restoreTarget.filename })
			});

			if (!response.ok) {
				const data = await response.json().catch(() => ({ error: 'Unknown error' }));
				throw new Error(data.error || 'Restore request failed');
			}

			// Close confirmation modal — show full-screen overlay
			restoreTarget = null;

			// Wait for the async restore to start (1s delay) + process restart
			await new Promise((r) => setTimeout(r, 3000));

			// Poll /api/health until the server comes back
			const recovered = await pollHealth();

			if (recovered) {
				// Server is back — clear auth and redirect to login
				pb.authStore.clear();
				try {
					document.cookie = 'pb_auth=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT';
				} catch {
					// Continue to login even if the browser rejects cookie deletion.
				}
				window.location.href = '/admin/login';
			} else {
				restoreError = 'timeout';
				restoreInProgress = false;
			}
		} catch (err) {
			console.error('Restore failed:', err);
			restoreError = err instanceof Error ? err.message : 'Unknown error';
			restoreInProgress = false;
		}
	}

	async function pollHealth(): Promise<boolean> {
		const maxAttempts = 60; // ~2 minutes
		for (let i = 0; i < maxAttempts; i++) {
			try {
				const controller = new AbortController();
				const timeout = setTimeout(() => controller.abort(), 3000);
				const response = await fetch('/api/health', { signal: controller.signal });
				clearTimeout(timeout);
				if (response.ok) {
					// Give the server a moment to fully initialize
					await new Promise((r) => setTimeout(r, 500));
					return true;
				}
			} catch {
				// Expected — server is restarting
			}
			await new Promise((r) => setTimeout(r, 2000));
		}
		return false;
	}

	async function triggerBackup() {
		// The disabled attribute covers clicks; this guard also covers keyboard
		// repeats or anything that fires before the re-render lands.
		if (backupRunning) return;
		backupRunning = true;
		backupFeedback = null;
		try {
			const response = await fetch('/api/admin/backup', {
				method: 'POST',
				headers: pb.authStore.isValid ? { Authorization: `Bearer ${pb.authStore.token}` } : {}
			});
			if (!response.ok) {
				// Leave the current list alone: nothing new was created.
				backupFeedback = response.status === 409 ? 'busy' : 'failed';
				return;
			}
			const data = await response.json().catch(() => ({}));
			backupFeedback = data?.retention_warning ? 'retention_warning' : 'success';
			await loadBackupStatus();
		} catch (err) {
			console.error('Backup failed:', err);
			backupFeedback = 'failed';
		} finally {
			backupRunning = false;
		}
	}

	function formatBytes(bytes: number): string {
		if (bytes === 0) return '0 B';
		const k = 1024;
		const sizes = ['B', 'KB', 'MB', 'GB'];
		const i = Math.floor(Math.log(bytes) / Math.log(k));
		return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
	}

	async function loadChangelog() {
		try {
			const response = await fetch('/CHANGELOG.md', { cache: 'no-store' });
			if (!response.ok) {
				changelogLoading = false;
				return;
			}
			const text = await response.text();
			allChangelogEntries = parseChangelog(text);
		} catch (err) {
			console.error('Failed to load changelog:', err);
		} finally {
			changelogLoading = false;
		}
	}

	function parseChangelog(markdown: string): ChangelogEntry[] {
		const entries: ChangelogEntry[] = [];
		// Split by version headers (## vX.X.X - Date or ## Unreleased - Date)
		const sections = markdown.split(/^## /m).filter((s) => s.trim());

		for (const section of sections) {
			if (section.startsWith('Changelog') || section.startsWith('#')) continue;

			const lines = section.split('\n');
			const headerLine = lines[0]?.trim() || '';

			// Parse header: "v1.0.0 - January 26, 2026" or "Unreleased - January 26, 2026"
			const headerMatch = headerLine.match(/^(v?\d+\.\d+\.\d+|Unreleased)\s*-\s*(.+)$/i);
			if (!headerMatch) continue;

			const entry: ChangelogEntry = {
				version: headerMatch[1],
				date: headerMatch[2].trim(),
				bugs: [],
				features: [],
				other: [],
				upgradeNotes: [],
				prLinks: ''
			};

			let currentSection = '';
			// ### Upgrade notes keeps bold sub-labels such as **API keys:**. In the legacy
			// bold form those labels are peers, so they end the notes.
			let legacyNotes = false;
			for (let i = 1; i < lines.length; i++) {
				const line = lines[i].trim();
				if (!line || line === '---') continue;

				const legacyHeading = line.match(/^\*\*Upgrade notes:?\*\*:?\s*(.*)$/i);
				if (/^###\s+Upgrade notes:?$/i.test(line)) {
					currentSection = 'upgradeNotes';
					legacyNotes = false;
				} else if (legacyHeading) {
					currentSection = 'upgradeNotes';
					legacyNotes = true;
					if (legacyHeading[1]) entry.upgradeNotes.push(legacyHeading[1]);
				} else if (/^#{1,3}\s/.test(line)) {
					currentSection = '';
				} else if (line.startsWith('**Bugs Fixed:**')) {
					currentSection = 'bugs';
				} else if (line.startsWith('**New Features:**')) {
					currentSection = 'features';
				} else if (line.startsWith('**Other Changes:**')) {
					currentSection = 'other';
				} else if (line.startsWith('**Pull Requests:**')) {
					entry.prLinks = line.replace('**Pull Requests:**', '').trim();
					currentSection = '';
				} else if (currentSection === 'upgradeNotes') {
					const isLabel = /^\*\*[^*]+:\*\*/.test(line);
					if (line.startsWith('- ')) {
						entry.upgradeNotes.push(line.substring(2).trim());
					} else if (isLabel && legacyNotes) {
						currentSection = '';
					} else if (!isLabel && lines[i - 1].trim() && entry.upgradeNotes.length > 0) {
						entry.upgradeNotes[entry.upgradeNotes.length - 1] += ` ${line}`;
					} else {
						entry.upgradeNotes.push(line);
					}
				} else if (line.startsWith('- ') && currentSection) {
					const item = line.substring(2).trim();
					if (currentSection === 'bugs') entry.bugs.push(item);
					else if (currentSection === 'features') entry.features.push(item);
					else if (currentSection === 'other') entry.other.push(item);
				}
			}

			if (
				entry.bugs.length > 0 ||
				entry.features.length > 0 ||
				entry.other.length > 0 ||
				entry.upgradeNotes.length > 0
			) {
				entries.push(entry);
			}
		}

		return entries;
	}
</script>

<svelte:head>
	<title>{$t('admin.about_page.page_title')} | {$brandName}</title>
</svelte:head>

<div class="max-w-4xl mx-auto p-6">
	<div class="card p-6">
		<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-4">
			<h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
				{$t('admin.about_page.title')}
			</h1>
			<div class="flex flex-wrap items-center gap-2">
				<span
					class="px-3 py-1 text-sm font-mono bg-gray-100 dark:bg-gray-700 text-gray-700 dark:text-gray-300 rounded-lg"
				>
					{appVersion}
				</span>
				<button
					type="button"
					class="p-2 text-gray-500 hover:text-gray-700 dark:hover:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 rounded-lg transition-colors disabled:opacity-50"
					onclick={() => forceVersionCheck()}
					disabled={$isCheckingVersion}
					title={$t('admin.about_page.check_for_updates')}
				>
					<svg
						class="w-4 h-4 {$isCheckingVersion ? 'animate-spin' : ''}"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
						/>
					</svg>
				</button>
				{#if $newVersionAvailable}
					<span
						class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium rounded-full bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 whitespace-nowrap"
					>
						<svg
							class="w-3 h-3 flex-shrink-0"
							fill="none"
							viewBox="0 0 24 24"
							stroke="currentColor"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M5 10l7-7m0 0l7 7m-7-7v18"
							/>
						</svg>
						{$t('admin.about_page.new_version_available', { values: { version: $latestVersion } })}
					</span>
				{/if}
			</div>
		</div>

		<p class="text-gray-600 dark:text-gray-400 mb-6">
			{$t('admin.about_page.description')}
		</p>

		<div class="flex flex-wrap gap-3 mb-6">
			<a
				href="https://github.com/jesposito/Facet/issues/new"
				target="_blank"
				rel="noopener noreferrer"
				class="btn btn-primary inline-flex items-center gap-2"
			>
				<svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
					<path
						d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"
					/>
				</svg>
				{$t('admin.about_page.report_issue')}
			</a>
			<a
				href="https://github.com/jesposito/Facet"
				target="_blank"
				rel="noopener noreferrer"
				class="btn btn-primary inline-flex items-center gap-2"
			>
				<svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
					<path
						d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"
					/>
				</svg>
				{$t('admin.about_page.view_github')}
			</a>
			<a
				href="https://discord.gg/eKg4MhMkVJ"
				target="_blank"
				rel="noopener noreferrer"
				class="btn btn-primary inline-flex items-center gap-2"
			>
				<svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24">
					<path
						d="M20.317 4.37a19.791 19.791 0 0 0-4.885-1.515.074.074 0 0 0-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 0 0-5.487 0 12.64 12.64 0 0 0-.617-1.25.077.077 0 0 0-.079-.037A19.736 19.736 0 0 0 3.677 4.37a.07.07 0 0 0-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 0 0 .031.057 19.9 19.9 0 0 0 5.993 3.03.078.078 0 0 0 .084-.028 14.09 14.09 0 0 0 1.226-1.994.076.076 0 0 0-.041-.106 13.107 13.107 0 0 1-1.872-.892.077.077 0 0 1-.008-.128 10.2 10.2 0 0 0 .372-.292.074.074 0 0 1 .077-.01c3.928 1.793 8.18 1.793 12.062 0a.074.074 0 0 1 .078.01c.12.098.246.198.373.292a.077.077 0 0 1-.006.127 12.299 12.299 0 0 1-1.873.892.077.077 0 0 0-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 0 0 .084.028 19.839 19.839 0 0 0 6.002-3.03.077.077 0 0 0 .032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 0 0-.031-.03zM8.02 15.33c-1.183 0-2.157-1.085-2.157-2.419 0-1.333.956-2.419 2.157-2.419 1.21 0 2.176 1.096 2.157 2.42 0 1.333-.956 2.418-2.157 2.418zm7.975 0c-1.183 0-2.157-1.085-2.157-2.419 0-1.333.955-2.419 2.157-2.419 1.21 0 2.176 1.096 2.157 2.42 0 1.333-.946 2.418-2.157 2.418z"
					/>
				</svg>
				{$t('admin.about_page.join_discord')}
			</a>
		</div>

		<!-- Support Section -->
		<div
			class="bg-gradient-to-r from-amber-50 to-yellow-50 dark:from-amber-900/20 dark:to-yellow-900/20 border border-amber-200 dark:border-amber-800 rounded-lg p-4 mb-8"
		>
			<div class="flex items-start gap-4">
				<div class="flex-shrink-0 text-amber-600 dark:text-amber-400">
					<svg class="w-6 h-6" fill="currentColor" viewBox="0 0 24 24">
						<path
							d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"
						/>
					</svg>
				</div>
				<div class="flex-1">
					<h3 class="font-medium text-amber-900 dark:text-amber-100 mb-1">
						{$t('admin.about_page.support_title')}
					</h3>
					<p class="text-sm text-amber-700 dark:text-amber-300 mb-3">
						{$t('admin.about_page.support_description')}
					</p>
					<a
						href="https://buymeacoffee.com/jesposito"
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-2 px-4 py-2 bg-amber-500 hover:bg-amber-600 text-gray-900 font-medium rounded-lg transition-colors"
					>
						<svg class="w-5 h-5" viewBox="0 0 24 24" fill="currentColor">
							<path
								d="M20.216 6.415l-.132-.666c-.119-.598-.388-1.163-1.001-1.379-.197-.069-.42-.098-.57-.241-.152-.143-.196-.366-.231-.572-.065-.378-.125-.756-.192-1.133-.057-.325-.102-.69-.25-.987-.195-.4-.597-.634-.996-.788a5.723 5.723 0 00-.626-.194c-1-.263-2.05-.36-3.077-.416a25.834 25.834 0 00-3.7.062c-.915.083-1.88.184-2.75.5-.318.116-.646.256-.888.501-.297.302-.393.77-.177 1.146.154.267.415.456.692.58.36.162.737.284 1.123.366 1.075.238 2.189.331 3.287.37 1.218.05 2.437.01 3.65-.118.299-.033.598-.073.896-.119.352-.054.578-.513.474-.834-.124-.383-.457-.531-.834-.473-.466.074-.96.108-1.382.146-1.177.08-2.358.082-3.536.006a22.228 22.228 0 01-1.157-.107c-.086-.01-.18-.025-.258-.036-.243-.036-.484-.08-.724-.13-.111-.027-.111-.185 0-.212h.005c.277-.06.557-.108.838-.147h.002c.131-.009.263-.032.394-.048a25.076 25.076 0 013.426-.12c.674.019 1.347.067 2.017.144l.228.031c.267.04.533.088.798.145.392.085.895.113 1.07.542.055.137.08.288.111.431l.319 1.484a.237.237 0 01-.199.284h-.003c-.037.006-.075.01-.112.015a36.704 36.704 0 01-4.743.295 37.059 37.059 0 01-4.699-.304c-.14-.017-.293-.042-.417-.06-.326-.048-.649-.108-.973-.161-.393-.065-.768-.032-1.123.161-.29.16-.527.404-.675.701-.154.316-.199.66-.267 1-.069.34-.176.707-.135 1.056.087.753.613 1.365 1.37 1.502a39.69 39.69 0 0011.343.376.483.483 0 01.535.53l-.071.697-1.018 9.907c-.041.41-.047.832-.125 1.237-.122.637-.553 1.028-1.182 1.171-.577.131-1.165.2-1.756.205-.656.004-1.31-.025-1.966-.022-.699.004-1.556-.06-2.095-.58-.475-.458-.54-1.174-.605-1.793l-.731-7.013-.322-3.094c-.037-.351-.286-.695-.678-.678-.336.015-.718.3-.678.679l.228 2.185.949 9.112c.147 1.344 1.174 2.068 2.446 2.272.742.12 1.503.144 2.257.156.966.016 1.942.053 2.892-.122 1.408-.258 2.465-1.198 2.616-2.657.34-3.332.683-6.663 1.024-9.995l.215-2.087a.484.484 0 01.39-.426c.402-.078.787-.212 1.074-.518.455-.488.546-1.124.385-1.766zm-1.478.772c-.145.137-.363.201-.578.233-2.416.359-4.866.54-7.308.46-1.748-.06-3.477-.254-5.207-.498-.17-.024-.353-.055-.47-.18-.22-.236-.111-.71-.054-.995.052-.26.152-.609.463-.646.484-.057 1.046.148 1.526.22.577.088 1.156.159 1.737.212 2.48.226 5.002.19 7.472-.14.45-.06.899-.13 1.345-.21.399-.072.84-.206 1.08.206.166.281.188.657.162.974a.544.544 0 01-.169.364z"
							/>
						</svg>
						{$t('admin.about_page.buy_coffee')}
					</a>
				</div>
			</div>
		</div>

		<!-- Backup Section -->
		<div class="border-t border-gray-200 dark:border-gray-700 pt-6 mb-6">
			<div class="flex items-center justify-between mb-4">
				<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
					{$t('admin.about_page.backup_title')}
				</h2>
				<button
					type="button"
					onclick={triggerBackup}
					disabled={backupRunning}
					class="btn btn-primary inline-flex items-center gap-2 text-sm disabled:opacity-50"
				>
					{#if backupRunning}
						<svg class="w-4 h-4 animate-spin" fill="none" viewBox="0 0 24 24" aria-hidden="true">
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
						{$t('admin.about_page.backup_running')}
					{:else}
						<svg
							class="w-4 h-4"
							fill="none"
							viewBox="0 0 24 24"
							stroke="currentColor"
							aria-hidden="true"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
							/>
						</svg>
						{$t('admin.about_page.backup_now')}
					{/if}
				</button>
			</div>

			<div aria-live="polite" data-testid="backup-feedback">
				{#if backupFeedback === 'success'}
					<p
						role="status"
						class="mb-4 rounded-lg border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-800 dark:border-green-800 dark:bg-green-900/30 dark:text-green-300"
					>
						{$t('admin.about_page.backup_success')}
					</p>
				{:else if backupFeedback === 'retention_warning'}
					<p
						role="status"
						class="mb-4 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800 dark:border-amber-800 dark:bg-amber-900/30 dark:text-amber-300"
					>
						{$t('admin.about_page.backup_retention_warning')}
						<a href="/admin/alerts" class="font-medium underline">
							{$t('admin.about_page.backup_view_alerts')}
						</a>
					</p>
				{:else if backupFeedback === 'busy' || backupFeedback === 'failed'}
					<p
						role="alert"
						class="mb-4 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800 dark:border-red-800 dark:bg-red-900/30 dark:text-red-300"
					>
						{backupFeedback === 'busy'
							? $t('admin.about_page.backup_busy')
							: $t('admin.about_page.backup_failed')}
					</p>
				{/if}
			</div>

			{#if backupStatusError && !backupLoading}
				<div
					role="alert"
					class="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800 dark:border-red-800 dark:bg-red-900/30 dark:text-red-300"
				>
					<span>{$t('admin.about_page.backup_status_failed')}</span>
					<button type="button" class="btn btn-ghost text-sm" onclick={retryBackupStatus}>
						{$t('admin.about_page.backup_status_retry')}
					</button>
				</div>
			{/if}

			{#if backupLoading}
				<div class="animate-pulse text-sm text-gray-500 dark:text-gray-400">
					{$t('admin.layout.loading')}
				</div>
			{:else if backupStatusLoaded}
				<div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4">
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 text-sm">
						<div>
							<span class="text-gray-500 dark:text-gray-400">
								{$t('admin.about_page.backup_last')}
							</span>
							<p class="font-medium text-gray-900 dark:text-white mt-0.5">
								{#if lastBackup}
									{new Date(lastBackup.created).toLocaleString()}
								{:else}
									{$t('admin.about_page.backup_never')}
								{/if}
							</p>
						</div>
						<div>
							<span class="text-gray-500 dark:text-gray-400">
								{$t('admin.about_page.backup_count')}
							</span>
							<p class="font-medium text-gray-900 dark:text-white mt-0.5">{backupCount}</p>
						</div>
						<div>
							<span class="text-gray-500 dark:text-gray-400">
								{$t('admin.about_page.backup_location')}
							</span>
							<p class="font-medium font-mono text-xs text-gray-900 dark:text-white mt-0.5">
								{backupDir || '/data/backups'}
							</p>
						</div>
					</div>
					{#if lastBackup}
						<div
							class="mt-3 pt-3 border-t border-gray-200 dark:border-gray-700 text-xs text-gray-500 dark:text-gray-400"
						>
							{$t('admin.about_page.backup_latest_file')}: {lastBackup.filename} ({formatBytes(
								lastBackup.size
							)})
						</div>
					{/if}

					<!-- Expandable backup list with restore -->
					{#if allBackups.length > 0}
						<div class="mt-3 pt-3 border-t border-gray-200 dark:border-gray-700">
							<button
								type="button"
								class="flex items-center gap-1 text-xs font-medium text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-gray-200 transition-colors"
								onclick={() => (showBackupList = !showBackupList)}
							>
								<svg
									class="w-3 h-3 transition-transform {showBackupList ? 'rotate-90' : ''}"
									fill="none"
									viewBox="0 0 24 24"
									stroke="currentColor"
								>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M9 5l7 7-7 7"
									/>
								</svg>
								{showBackupList
									? $t('admin.about_page.hide_backups')
									: $t('admin.about_page.show_all_backups')}
							</button>

							{#if showBackupList}
								<div class="mt-2 space-y-1">
									{#each allBackups as backup}
										<div
											class="flex items-center justify-between py-1.5 px-2 rounded hover:bg-gray-100 dark:hover:bg-gray-700/50 transition-colors"
										>
											<div class="flex-1 min-w-0">
												<span
													class="text-xs font-mono text-gray-700 dark:text-gray-300 truncate block"
												>
													{backup.filename}
												</span>
												<span class="text-xs text-gray-500 dark:text-gray-400">
													{new Date(backup.created).toLocaleString()} — {formatBytes(backup.size)}
												</span>
											</div>
											<button
												type="button"
												class="flex-shrink-0 ml-2 px-2 py-1 text-xs font-medium text-amber-700 dark:text-amber-400 hover:bg-amber-100 dark:hover:bg-amber-900/30 rounded transition-colors"
												onclick={() => (restoreTarget = backup)}
											>
												{$t('admin.about_page.restore_button')}
											</button>
										</div>
									{/each}
								</div>
							{/if}
						</div>
					{/if}
				</div>
				<p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
					{$t('admin.about_page.backup_schedule_note')}
				</p>
			{/if}
		</div>

		<!-- Changelog Section -->
		<div class="border-t border-gray-200 dark:border-gray-700 pt-6">
			<h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
				{$t('admin.about_page.changelog_title')}
			</h2>

			{#if changelogLoading}
				<div class="animate-pulse text-sm text-gray-500 dark:text-gray-400">
					{$t('admin.about_page.changelog_loading')}
				</div>
			{:else if changelogEntries.length === 0}
				<p class="text-sm text-gray-500 dark:text-gray-400">
					{$t('admin.about_page.changelog_empty_before_link')}
					<a
						href="https://github.com/jesposito/Facet/releases"
						target="_blank"
						rel="noopener noreferrer"
						class="text-primary-600 dark:text-primary-400 hover:underline"
					>
						{$t('admin.about_page.changelog_empty_link')}
					</a>
					{$t('admin.about_page.changelog_empty_after_link')}
				</p>
			{:else}
				<div class="space-y-4">
					{#each changelogEntries as entry}
						<div class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4">
							<div class="flex items-center justify-between mb-2">
								<span class="font-medium text-gray-900 dark:text-white">{entry.version}</span>
								<span class="text-xs text-gray-500 dark:text-gray-400">{entry.date}</span>
							</div>

							{#if entry.upgradeNotes.length > 0}
								<div class="mb-2" data-testid="upgrade-notes">
									<h3 class="text-xs font-semibold text-amber-800 dark:text-amber-300 uppercase">
										{$t('admin.about_page.upgrade_notes')}
									</h3>
									<ul class="mt-1 text-sm text-gray-600 dark:text-gray-400 space-y-0.5">
										{#each entry.upgradeNotes as note}
											<li class="flex items-start gap-2">
												<span class="text-amber-600 mt-0.5" aria-hidden="true">•</span>
												<div class="min-w-0 break-words [&_a]:underline">
													{@html parseMarkdown(note)}
												</div>
											</li>
										{/each}
									</ul>
								</div>
							{/if}

							{#if entry.bugs.length > 0}
								<div class="mb-2">
									<span class="text-xs font-semibold text-red-600 dark:text-red-400 uppercase">
										{$t('admin.about_page.bug_fixes')}
									</span>
									<ul class="mt-1 text-sm text-gray-600 dark:text-gray-400 space-y-0.5">
										{#each entry.bugs as bug}
											<li class="flex items-start gap-2">
												<span class="text-red-500 mt-0.5">•</span>
												<span>{bug}</span>
											</li>
										{/each}
									</ul>
								</div>
							{/if}

							{#if entry.features.length > 0}
								<div class="mb-2">
									<span class="text-xs font-semibold text-green-700 dark:text-green-400 uppercase">
										{$t('admin.about_page.new_features')}
									</span>
									<ul class="mt-1 text-sm text-gray-600 dark:text-gray-400 space-y-0.5">
										{#each entry.features as feature}
											<li class="flex items-start gap-2">
												<span class="text-green-500 mt-0.5">•</span>
												<span>{feature}</span>
											</li>
										{/each}
									</ul>
								</div>
							{/if}

							{#if entry.other.length > 0}
								<div class="mb-2">
									<span class="text-xs font-semibold text-blue-600 dark:text-blue-400 uppercase">
										{$t('admin.about_page.other_changes')}
									</span>
									<ul class="mt-1 text-sm text-gray-600 dark:text-gray-400 space-y-0.5">
										{#each entry.other as item}
											<li class="flex items-start gap-2">
												<span class="text-blue-500 mt-0.5">•</span>
												<span>{item}</span>
											</li>
										{/each}
									</ul>
								</div>
							{/if}
						</div>
					{/each}
				</div>

				<div class="mt-6 flex flex-col items-center gap-2">
					{#if hasMoreChangelog}
						<button onclick={showMoreChangelog} class="btn btn-ghost text-sm">
							{$t('admin.about_page.show_more', {
								values: { count: allChangelogEntries.length - visibleChangelogCount }
							})}
						</button>
					{/if}
					<a
						href="https://github.com/jesposito/Facet/blob/main/CHANGELOG.md"
						target="_blank"
						rel="noopener noreferrer"
						class="text-sm text-primary-700 dark:text-primary-400 hover:underline"
					>
						{$t('admin.about_page.view_full_changelog')}
					</a>
				</div>
			{/if}
		</div>
	</div>
</div>

<!-- Restore Confirmation Modal -->
{#if restoreTarget && !restoreInProgress}
	<div
		class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
	>
		<div class="bg-white dark:bg-gray-800 rounded-xl shadow-xl max-w-md w-full p-6">
			<div class="flex items-center gap-3 mb-4">
				<div
					class="w-10 h-10 rounded-full bg-amber-100 dark:bg-amber-900/30 flex items-center justify-center flex-shrink-0"
				>
					<svg
						class="w-5 h-5 text-amber-600 dark:text-amber-400"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
						/>
					</svg>
				</div>
				<h3 class="text-lg font-semibold text-gray-900 dark:text-white">
					{$t('admin.about_page.restore_confirm_title')}
				</h3>
			</div>

			<p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
				{$t('admin.about_page.restore_confirm_message')}
			</p>

			<div class="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-3 mb-3 text-xs">
				<div class="font-mono text-gray-700 dark:text-gray-300">{restoreTarget.filename}</div>
				<div class="text-gray-500 dark:text-gray-400 mt-1">
					{new Date(restoreTarget.created).toLocaleString()} — {formatBytes(restoreTarget.size)}
				</div>
			</div>

			<p class="text-xs text-red-600 dark:text-red-400 mb-4">
				{$t('admin.about_page.restore_confirm_warning')}
			</p>

			<div class="flex justify-end gap-2">
				<button type="button" class="btn btn-ghost text-sm" onclick={() => (restoreTarget = null)}>
					{$t('shared.actions.cancel')}
				</button>
				<button
					type="button"
					class="px-4 py-2 text-sm font-medium text-white bg-amber-600 hover:bg-amber-700 rounded-lg transition-colors"
					onclick={performRestore}
				>
					{$t('admin.about_page.restore_confirm_button')}
				</button>
			</div>
		</div>
	</div>
{/if}

<!-- Restore In-Progress Overlay -->
{#if restoreInProgress}
	<div
		class="fixed inset-0 bg-gray-900/95 z-[100] flex items-center justify-center"
		role="alert"
		aria-live="assertive"
	>
		<div class="text-center max-w-md px-6">
			<div
				class="w-16 h-16 mx-auto mb-6 rounded-full bg-amber-500/20 flex items-center justify-center"
			>
				<svg class="w-8 h-8 text-amber-400 animate-spin" fill="none" viewBox="0 0 24 24">
					<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"
					></circle>
					<path
						class="opacity-75"
						fill="currentColor"
						d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
					></path>
				</svg>
			</div>
			<h2 class="text-xl font-semibold text-white mb-2">
				{$t('admin.about_page.restore_overlay_title')}
			</h2>
			<p class="text-gray-400 text-sm">{$t('admin.about_page.restore_overlay_message')}</p>
		</div>
	</div>
{/if}

<!-- Restore Error -->
{#if restoreError && !restoreInProgress}
	<div class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4" role="alert">
		<div class="bg-white dark:bg-gray-800 rounded-xl shadow-xl max-w-md w-full p-6">
			<div class="flex items-center gap-3 mb-4">
				<div
					class="w-10 h-10 rounded-full bg-red-100 dark:bg-red-900/30 flex items-center justify-center flex-shrink-0"
				>
					<svg
						class="w-5 h-5 text-red-600 dark:text-red-400"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M6 18L18 6M6 6l12 12"
						/>
					</svg>
				</div>
				<h3 class="text-lg font-semibold text-gray-900 dark:text-white">
					{restoreError === 'timeout'
						? $t('admin.about_page.restore_timeout')
						: $t('admin.about_page.restore_failed')}
				</h3>
			</div>
			{#if restoreError !== 'timeout'}
				<p class="text-sm text-gray-600 dark:text-gray-400 mb-4">{restoreError}</p>
			{/if}
			<div class="flex justify-end">
				<button type="button" class="btn btn-primary text-sm" onclick={() => (restoreError = '')}>
					{$t('shared.actions.close')}
				</button>
			</div>
		</div>
	</div>
{/if}
