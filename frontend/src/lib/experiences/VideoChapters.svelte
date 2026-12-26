<script lang="ts">
	import { t } from 'svelte-i18n';
	import type { ExperienceLesson } from './types';
	import { experienceProviderPage, safeExperienceUrl } from './types';
	let {
		title,
		lessons,
		presentation = 'stack'
	}: {
		title: string;
		lessons: ExperienceLesson[];
		presentation?: 'stack' | 'sidebar' | 'spotlight';
	} = $props();
	let selected = $state('');
	let active = $derived(lessons.find((l) => l.id === selected) || lessons[0]);
	let providerPage = $derived(experienceProviderPage(active?.src));
	let player: HTMLMediaElement | undefined = $state();
	let failed = $state(false);
	function choose(id: string) {
		const changingChapter = active?.id !== id;
		player?.pause();
		selected = id;
		if (changingChapter) failed = false;
	}
	$effect(() => {
		const current = player;
		// Server-rendered media can fail before hydration attaches onerror.
		if (current?.error) failed = true;
		return () => current?.pause();
	});
</script>

<div class="experience-video" data-presentation={presentation}>
	{#if title}<h3>{title}</h3>{/if}
	{#if active}
		<div class="experience-player">
			{#key active.id + active.src}
				{#if providerPage}
					<div class="experience-provider-page">
						{#if safeExperienceUrl(active.poster)}<img
								src={safeExperienceUrl(active.poster)}
								alt=""
								loading="lazy"
							/>{/if}
						<a
							class="experience-provider-link"
							href={providerPage}
							target="_blank"
							rel="noopener noreferrer"
						>
							{$t('public.talks.watch_video')}
							<span class="sr-only">{active.title} {$t('shared.aria.opens_in_new_tab')}</span>
							<span aria-hidden="true">↗</span>
						</a>
					</div>
				{:else if safeExperienceUrl(active.src)}
					{#if /\.(mp3|m4a|wav|ogg|opus)(?:[?#]|$)/i.test(active.src)}
						<audio
							bind:this={player}
							controls
							preload="metadata"
							src={safeExperienceUrl(active.src)}
							onerror={() => (failed = true)}
							aria-label={active.title}
						></audio>
					{:else}
						<video
							bind:this={player}
							controls
							playsinline
							preload="metadata"
							src={safeExperienceUrl(active.src)}
							poster={safeExperienceUrl(active.poster) || undefined}
							onerror={() => (failed = true)}
							aria-label={active.title}
						>
							<track
								kind="captions"
								src={safeExperienceUrl(active.captions?.src) || undefined}
								srclang={active.captions?.language || 'en'}
								label={active.captions?.label || 'Captions'}
								default
							/>
						</video>
					{/if}
				{:else}<p class="experience-empty">A video will appear here once it has been added.</p>{/if}
			{/key}
		</div>
		{#if failed && !providerPage}<p class="experience-media-status" role="status">
				This recording couldn't load.{#if active.transcript}
					You can read the transcript below.{/if}
			</p>{/if}
		{#if lessons.length > 1}
			<div class="experience-chapters" aria-label={title || 'Video chapters'}>
				{#each lessons as lesson, i (lesson.id)}<button
						type="button"
						class:chosen={active.id === lesson.id}
						aria-pressed={active.id === lesson.id}
						onclick={() => choose(lesson.id)}
					>
						{#if safeExperienceUrl(lesson.poster)}<img
								src={safeExperienceUrl(lesson.poster)}
								alt=""
								loading="lazy"
							/>{/if}<span class="experience-chapter-label">
							<span>{i + 1}</span>{lesson.title || 'Untitled chapter'}
						</span>
					</button>{/each}
			</div>
		{/if}
		<h4>{active.title}</h4>
		{#if active.description}<p class="experience-description">{active.description}</p>{/if}
		{#if active.credit}<p class="experience-credit">{active.credit}</p>{/if}
		{#if active.transcript}<details>
				<summary>Read the transcript</summary>
				<div class="experience-transcript">{active.transcript}</div>
			</details>{/if}
	{:else}<p class="experience-empty">No chapters have been added yet.</p>{/if}
</div>
