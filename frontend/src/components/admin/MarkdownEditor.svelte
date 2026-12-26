<script lang="ts">
	import { onMount, onDestroy, tick } from 'svelte';
	import type { Editor, Extensions } from '@tiptap/core';

	interface Props {
		value: string;
		mode?: 'wysiwyg' | 'markdown';
		minHeight?: string;
		placeholder?: string;
		label?: string;
		toolbar?: 'full' | 'compact';
		onchange?: (value: string) => void;
		onreadinesschange?: (ready: boolean) => void;
	}

	let {
		value = $bindable(''),
		mode: initialMode = 'wysiwyg',
		minHeight = '200px',
		placeholder = 'Start writing...',
		label = 'Rich text editor',
		toolbar = 'full',
		onchange,
		onreadinesschange
	}: Props = $props();

	let currentMode = $state<'wysiwyg' | 'markdown'>('wysiwyg');
	let editorElement: HTMLDivElement | undefined = $state();
	let editor = $state.raw<Editor | null>(null);
	let isMounted = $state(false);
	let markdownText = $state('');
	let editorRevision = $state(0);
	let isUpdatingFromEditor = false;
	let isUpdatingFromProp = false;
	let destroyed = false;
	let editorExtensions: Extensions | null = null;
	let EditorClass: typeof Editor | null = null;

	let initializationExpired = false;
	let initializationDeadline: ReturnType<typeof setTimeout> | undefined;

	function clearInitializationDeadline() {
		clearTimeout(initializationDeadline);
		initializationDeadline = undefined;
	}

	async function finishInitialization() {
		clearInitializationDeadline();
		if (destroyed) return;
		isMounted = true;
		// Include the initialized toolbar/content, or the existing fallback, in layout.
		await tick();
		if (!destroyed) onreadinesschange?.(true);
	}

	// Restore preferred mode from localStorage or use prop.
	onMount(async () => {
		if (!destroyed) onreadinesschange?.(false);
		initializationDeadline = setTimeout(() => {
			initializationExpired = true;
			void finishInitialization();
		}, 15_000);
		try {
			const stored = localStorage.getItem('editor-preferred-mode');
			currentMode = stored === 'wysiwyg' || stored === 'markdown' ? stored : initialMode;
			markdownText = value || '';

			const [
				{ Editor },
				{ default: StarterKit },
				{ Markdown },
				{ default: Link },
				{ default: Image },
				{ default: Placeholder }
			] = await Promise.all([
				import('@tiptap/core'),
				import('@tiptap/starter-kit'),
				import('@tiptap/markdown'),
				import('@tiptap/extension-link'),
				import('@tiptap/extension-image'),
				import('@tiptap/extension-placeholder')
			]);
			if (destroyed || initializationExpired) return;

			const extensions: Extensions = [
				// Disable Link in StarterKit to avoid duplicate extension (v3 includes it by default).
				StarterKit.configure({ link: false }),
				Markdown,
				Link.configure({
					openOnClick: false,
					HTMLAttributes: { class: 'text-primary-600 underline' }
				}),
				Image,
				Placeholder.configure({ placeholder })
			];

			if (toolbar === 'full') {
				const [{ Table }, { default: TableRow }, { default: TableHeader }, { default: TableCell }] =
					await Promise.all([
						import('@tiptap/extension-table'),
						import('@tiptap/extension-table-row'),
						import('@tiptap/extension-table-header'),
						import('@tiptap/extension-table-cell')
					]);
				if (destroyed || initializationExpired) return;
				extensions.push(Table.configure({ resizable: true }), TableRow, TableHeader, TableCell);
			}

			// Flush pending mode changes before using the bound editor element.
			await tick();
			if (destroyed || initializationExpired) return;
			// Install only the complete initialization; expired imports never replace fallback layout.
			EditorClass = Editor;
			editorExtensions = extensions;
			if (currentMode === 'wysiwyg' && editorElement) createEditor();
		} catch (err) {
			if (destroyed || initializationExpired) return;
			console.error('[MarkdownEditor] Failed to initialize TipTap editor:', err);
		}
		await finishInitialization();
	});

	function createEditor() {
		if (!EditorClass || !editorExtensions || !editorElement || destroyed || initializationExpired)
			return;
		editor?.destroy();
		// Pass empty content on init — we set markdown content after creation
		// because TipTap's `content` option expects HTML, not markdown.
		editor = new EditorClass({
			element: editorElement,
			extensions: editorExtensions,
			content: '',
			editorProps: {
				attributes: {
					role: 'textbox',
					'aria-label': label,
					'aria-multiline': 'true'
				}
			},
			onUpdate: ({ editor: ed }) => {
				if (isUpdatingFromProp) return;
				isUpdatingFromEditor = true;
				const md = ed.getMarkdown();
				value = md;
				markdownText = md;
				onchange?.(md);
				isUpdatingFromEditor = false;
				editorRevision++;
			},
			onSelectionUpdate: () => {
				editorRevision++;
			}
		});
		// Set initial content via the Markdown extension's setContent
		const initialContent = markdownText || value || '';
		if (initialContent) {
			isUpdatingFromProp = true;
			// TipTap v3: pass content as a string with `contentType: 'markdown'` so the
			// Markdown extension parses it (preserving blank-line/paragraph spacing).
			// The old v2 3-arg form `(content, false, { preserveWhitespace })` silently
			// fell back to HTML parsing, collapsing spacing on edit-load (#443).
			editor.commands.setContent(initialContent, { contentType: 'markdown', emitUpdate: false });
			isUpdatingFromProp = false;
		}
	}

	onDestroy(() => {
		if (!destroyed) onreadinesschange?.(false);
		destroyed = true;
		clearInitializationDeadline();
		editor?.destroy();
	});

	// Sync external value changes into the editor
	$effect(() => {
		if (!editor || !isMounted || isUpdatingFromEditor) return;
		const currentValue = value;
		const editorMd = editor.getMarkdown();
		// Normalize both values to avoid false positives from whitespace differences
		if (currentValue?.trim() !== editorMd?.trim()) {
			isUpdatingFromProp = true;
			editor.commands.setContent(currentValue || '', {
				contentType: 'markdown',
				emitUpdate: false
			});
			markdownText = currentValue || '';
			isUpdatingFromProp = false;
		}
	});

	function toggleMode() {
		if (currentMode === 'wysiwyg') {
			markdownText = editor?.getMarkdown() ?? value;
			currentMode = 'markdown';
		} else {
			value = markdownText;
			onchange?.(markdownText);
			currentMode = 'wysiwyg';
			// The {#if} block destroys the old editorElement div, so we must
			// always recreate the editor on the new DOM node after Svelte renders it.
			queueMicrotask(() => {
				if (editorElement) {
					createEditor();
				}
			});
		}
		localStorage.setItem('editor-preferred-mode', currentMode);
	}

	function handleMarkdownInput(e: Event) {
		const target = e.target as HTMLTextAreaElement;
		markdownText = target.value;
		value = markdownText;
		onchange?.(markdownText);
	}

	function handleKeydown(e: KeyboardEvent) {
		if (activeDialog && e.key === 'Escape') {
			e.preventDefault();
			closeDialog();
			return;
		}
		if ((e.metaKey || e.ctrlKey) && e.shiftKey && (e.key === 'm' || e.key === 'M')) {
			e.preventDefault();
			toggleMode();
		}
	}

	// Toolbar action helpers
	function cmd(
		command:
			| 'toggleBold'
			| 'toggleItalic'
			| 'toggleStrike'
			| 'toggleBulletList'
			| 'toggleOrderedList'
			| 'toggleBlockquote'
			| 'toggleCode'
			| 'toggleCodeBlock'
			| 'setHorizontalRule'
			| 'undo'
			| 'redo'
	) {
		editor?.chain().focus()[command]().run();
	}

	function isActive(_revision: number, name: string, attrs?: Record<string, unknown>): boolean {
		return editor?.isActive(name, attrs) ?? false;
	}

	/** Validate URL against safe protocol allowlist */
	function isSafeUrl(url: string): boolean {
		const trimmed = url.trim().toLowerCase();
		return (
			trimmed.startsWith('https://') ||
			trimmed.startsWith('http://') ||
			trimmed.startsWith('mailto:') ||
			trimmed.startsWith('/')
		);
	}

	// Inline dialog state (replaces window.prompt/alert)
	type DialogType = 'link' | 'image' | null;
	let activeDialog: DialogType = $state(null);
	let dialogInput = $state('');
	let dialogError = $state('');
	let dialogRef: HTMLDivElement | undefined = $state();
	let dialogPreviousFocus: HTMLElement | null = $state(null);

	async function openDialog(type: Exclude<DialogType, null>) {
		dialogPreviousFocus = document.activeElement as HTMLElement;
		activeDialog = type;
		dialogInput = '';
		dialogError = '';
		await tick();
		dialogRef?.querySelector<HTMLInputElement>('input')?.focus();
	}

	function openLinkDialog() {
		void openDialog('link');
	}

	function openImageDialog() {
		void openDialog('image');
	}

	function confirmDialog() {
		const url = dialogInput.trim();
		if (!url) {
			dialogError = activeDialog === 'link' ? 'Please enter a URL.' : 'Please enter an image URL.';
			return;
		}
		if (!isSafeUrl(url)) {
			dialogError = 'Only http://, https://, mailto:, and relative URLs are allowed.';
			return;
		}
		if (activeDialog === 'link') {
			editor?.chain().focus().setLink({ href: url }).run();
		} else if (activeDialog === 'image') {
			editor?.chain().focus().setImage({ src: url }).run();
		}
		closeDialog();
	}

	async function closeDialog() {
		const previousFocus = dialogPreviousFocus;
		dialogPreviousFocus = null;
		activeDialog = null;
		dialogInput = '';
		dialogError = '';
		await tick();
		if (previousFocus?.isConnected) previousFocus.focus();
	}

	function handleDialogKeydown(e: KeyboardEvent) {
		if (e.key === 'Tab' && dialogRef) {
			const focusable = dialogRef.querySelectorAll<HTMLElement>(
				'button:not([disabled]), input:not([disabled])'
			);
			if (focusable.length === 0) return;
			const first = focusable[0];
			const last = focusable[focusable.length - 1];
			if (e.shiftKey && document.activeElement === first) {
				e.preventDefault();
				last.focus();
			} else if (!e.shiftKey && document.activeElement === last) {
				e.preventDefault();
				first.focus();
			}
		}
	}

	function insertTable() {
		editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run();
	}

	let toolbarActive = $derived({
		bold: isActive(editorRevision, 'bold'),
		italic: isActive(editorRevision, 'italic'),
		strike: isActive(editorRevision, 'strike'),
		h1: isActive(editorRevision, 'heading', { level: 1 }),
		h2: isActive(editorRevision, 'heading', { level: 2 }),
		h3: isActive(editorRevision, 'heading', { level: 3 }),
		bulletList: isActive(editorRevision, 'bulletList'),
		orderedList: isActive(editorRevision, 'orderedList'),
		blockquote: isActive(editorRevision, 'blockquote'),
		code: isActive(editorRevision, 'code'),
		codeBlock: isActive(editorRevision, 'codeBlock'),
		link: isActive(editorRevision, 'link')
	});
</script>

<svelte:window onkeydown={handleKeydown} />

<div
	class="markdown-editor border border-gray-300 dark:border-gray-600 rounded-lg overflow-hidden bg-white dark:bg-gray-800"
>
	<!-- Toolbar -->
	{#if isMounted}
		<div
			role="toolbar"
			aria-label="Text formatting"
			class="flex flex-wrap items-center gap-0.5 px-2 py-1.5 border-b border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-900"
		>
			{#if currentMode === 'wysiwyg'}
				<!-- Formatting buttons -->
				<button
					type="button"
					class="toolbar-btn {toolbarActive.bold ? 'active' : ''}"
					onclick={() => cmd('toggleBold')}
					aria-label="Bold"
					title="Bold (Ctrl+B)"
				>
					<svg
						class="w-4 h-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2.5"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M6 4h8a4 4 0 0 1 4 4 4 4 0 0 1-4 4H6z" /><path
							d="M6 12h9a4 4 0 0 1 4 4 4 4 0 0 1-4 4H6z"
						/>
					</svg>
				</button>
				<button
					type="button"
					class="toolbar-btn {toolbarActive.italic ? 'active' : ''}"
					onclick={() => cmd('toggleItalic')}
					aria-label="Italic"
					title="Italic (Ctrl+I)"
				>
					<svg
						class="w-4 h-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<line x1="19" y1="4" x2="10" y2="4" /><line x1="14" y1="20" x2="5" y2="20" /><line
							x1="15"
							y1="4"
							x2="9"
							y2="20"
						/>
					</svg>
				</button>

				{#if toolbar === 'full'}
					<button
						type="button"
						class="toolbar-btn {toolbarActive.strike ? 'active' : ''}"
						onclick={() => cmd('toggleStrike')}
						aria-label="Strikethrough"
						title="Strikethrough"
					>
						<svg
							class="w-4 h-4"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<line x1="4" y1="12" x2="20" y2="12" /><path
								d="M17.5 7.5c0-2-1.5-3.5-5.5-3.5S6.5 5 6.5 7.5c0 4 11 4 11 8 0 2.5-2 3.5-5.5 3.5S6 17.5 6 16"
							/>
						</svg>
					</button>
				{/if}

				<span class="toolbar-sep"></span>

				{#if toolbar === 'full'}
					<button
						type="button"
						class="toolbar-btn {toolbarActive.h1 ? 'active' : ''}"
						onclick={() => editor?.chain().focus().toggleHeading({ level: 1 }).run()}
						aria-label="H1 Heading 1"
						title="Heading 1"
					>
						<span class="text-xs font-bold">H1</span>
					</button>
				{/if}
				<button
					type="button"
					class="toolbar-btn {toolbarActive.h2 ? 'active' : ''}"
					onclick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}
					aria-label="H2 Heading 2"
					title="Heading 2"
				>
					<span class="text-xs font-bold">H2</span>
				</button>
				<button
					type="button"
					class="toolbar-btn {toolbarActive.h3 ? 'active' : ''}"
					onclick={() => editor?.chain().focus().toggleHeading({ level: 3 }).run()}
					aria-label="H3 Heading 3"
					title="Heading 3"
				>
					<span class="text-xs font-bold">H3</span>
				</button>

				<span class="toolbar-sep"></span>

				<button
					type="button"
					class="toolbar-btn {toolbarActive.bulletList ? 'active' : ''}"
					onclick={() => cmd('toggleBulletList')}
					aria-label="Bullet list"
					title="Bullet list"
				>
					<svg
						class="w-4 h-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<line x1="9" y1="6" x2="20" y2="6" /><line x1="9" y1="12" x2="20" y2="12" /><line
							x1="9"
							y1="18"
							x2="20"
							y2="18"
						/><circle cx="4" cy="6" r="1" fill="currentColor" /><circle
							cx="4"
							cy="12"
							r="1"
							fill="currentColor"
						/><circle cx="4" cy="18" r="1" fill="currentColor" />
					</svg>
				</button>

				{#if toolbar === 'full'}
					<button
						type="button"
						class="toolbar-btn {toolbarActive.orderedList ? 'active' : ''}"
						onclick={() => cmd('toggleOrderedList')}
						aria-label="Ordered list"
						title="Ordered list"
					>
						<svg
							class="w-4 h-4"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<line x1="10" y1="6" x2="21" y2="6" /><line x1="10" y1="12" x2="21" y2="12" /><line
								x1="10"
								y1="18"
								x2="21"
								y2="18"
							/><text
								x="2"
								y="8"
								font-size="8"
								fill="currentColor"
								stroke="none"
								font-family="sans-serif"
							>
								1
							</text><text
								x="2"
								y="14"
								font-size="8"
								fill="currentColor"
								stroke="none"
								font-family="sans-serif"
							>
								2
							</text><text
								x="2"
								y="20"
								font-size="8"
								fill="currentColor"
								stroke="none"
								font-family="sans-serif"
							>
								3
							</text>
						</svg>
					</button>

					<button
						type="button"
						class="toolbar-btn {toolbarActive.blockquote ? 'active' : ''}"
						onclick={() => cmd('toggleBlockquote')}
						aria-label="Blockquote"
						title="Blockquote"
					>
						<svg class="w-4 h-4" viewBox="0 0 24 24" fill="currentColor">
							<path
								d="M4.583 17.321C3.553 16.227 3 15 3 13.011c0-3.5 2.457-6.637 6.03-8.188l.893 1.378c-3.335 1.804-3.987 4.145-4.247 5.621.537-.278 1.24-.375 1.929-.311 1.804.167 3.226 1.648 3.226 3.489a3.5 3.5 0 01-3.5 3.5 3.871 3.871 0 01-2.748-1.179zm10 0C13.553 16.227 13 15 13 13.011c0-3.5 2.457-6.637 6.03-8.188l.893 1.378c-3.335 1.804-3.987 4.145-4.247 5.621.537-.278 1.24-.375 1.929-.311 1.804.167 3.226 1.648 3.226 3.489a3.5 3.5 0 01-3.5 3.5 3.871 3.871 0 01-2.748-1.179z"
							/>
						</svg>
					</button>
				{/if}

				<span class="toolbar-sep"></span>

				<button
					type="button"
					class="toolbar-btn {toolbarActive.code ? 'active' : ''}"
					onclick={() => cmd('toggleCode')}
					aria-label="Inline code"
					title="Inline code"
				>
					<svg
						class="w-4 h-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<polyline points="16 18 22 12 16 6" /><polyline points="8 6 2 12 8 18" />
					</svg>
				</button>

				{#if toolbar === 'full'}
					<button
						type="button"
						class="toolbar-btn {toolbarActive.codeBlock ? 'active' : ''}"
						onclick={() => cmd('toggleCodeBlock')}
						aria-label="Code block"
						title="Code block"
					>
						<svg
							class="w-4 h-4"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<rect x="3" y="3" width="18" height="18" rx="2" /><polyline
								points="14 15 18 12 14 9"
							/><polyline points="10 9 6 12 10 15" />
						</svg>
					</button>
				{/if}

				<button
					type="button"
					class="toolbar-btn {toolbarActive.link ? 'active' : ''}"
					onclick={openLinkDialog}
					aria-label="Insert link"
					title="Insert link"
				>
					<svg
						class="w-4 h-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M10 13a5 5 0 007.54.54l3-3a5 5 0 00-7.07-7.07l-1.72 1.71" /><path
							d="M14 11a5 5 0 00-7.54-.54l-3 3a5 5 0 007.07 7.07l1.71-1.71"
						/>
					</svg>
				</button>

				{#if toolbar === 'full'}
					<button
						type="button"
						class="toolbar-btn"
						onclick={openImageDialog}
						aria-label="Insert image"
						title="Insert image"
					>
						<svg
							class="w-4 h-4"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<rect x="3" y="3" width="18" height="18" rx="2" /><circle
								cx="8.5"
								cy="8.5"
								r="1.5"
							/><path d="M21 15l-5-5L5 21" />
						</svg>
					</button>

					<button
						type="button"
						class="toolbar-btn"
						onclick={insertTable}
						aria-label="Insert table"
						title="Insert table"
					>
						<svg
							class="w-4 h-4"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<rect x="3" y="3" width="18" height="18" rx="2" /><line
								x1="3"
								y1="9"
								x2="21"
								y2="9"
							/><line x1="3" y1="15" x2="21" y2="15" /><line x1="9" y1="3" x2="9" y2="21" /><line
								x1="15"
								y1="3"
								x2="15"
								y2="21"
							/>
						</svg>
					</button>

					<button
						type="button"
						class="toolbar-btn"
						onclick={() => cmd('setHorizontalRule')}
						aria-label="Horizontal rule"
						title="Horizontal rule"
					>
						<svg
							class="w-4 h-4"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
						>
							<line x1="3" y1="12" x2="21" y2="12" />
						</svg>
					</button>
				{/if}

				<span class="toolbar-sep"></span>

				<button
					type="button"
					class="toolbar-btn"
					onclick={() => cmd('undo')}
					aria-label="Undo"
					title="Undo (Ctrl+Z)"
				>
					<svg
						class="w-4 h-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M3 7v6h6" /><path d="M21 17a9 9 0 00-9-9 9 9 0 00-6 2.3L3 13" />
					</svg>
				</button>
				<button
					type="button"
					class="toolbar-btn"
					onclick={() => cmd('redo')}
					aria-label="Redo"
					title="Redo (Ctrl+Shift+Z)"
				>
					<svg
						class="w-4 h-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M21 7v6h-6" /><path d="M3 17a9 9 0 019-9 9 9 0 016 2.3L21 13" />
					</svg>
				</button>
			{/if}

			<!-- Spacer -->
			<div class="flex-1"></div>

			<!-- Mode toggle -->
			<button
				type="button"
				class="toolbar-btn px-2 gap-1 text-xs font-medium"
				onclick={toggleMode}
				aria-label={currentMode === 'wysiwyg'
					? 'Switch to Markdown (Ctrl+Shift+M)'
					: 'Switch to rich text (Ctrl+Shift+M)'}
				title="Toggle editor mode (Ctrl+Shift+M)"
			>
				{#if currentMode === 'wysiwyg'}
					<svg
						class="w-3.5 h-3.5"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<polyline points="16 18 22 12 16 6" /><polyline points="8 6 2 12 8 18" />
					</svg>
					<span>Markdown</span>
				{:else}
					<svg
						class="w-3.5 h-3.5"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M12 20h9" /><path d="M16.5 3.5a2.121 2.121 0 013 3L7 19l-4 1 1-4L16.5 3.5z" />
					</svg>
					<span>Rich text</span>
				{/if}
			</button>
		</div>
	{/if}

	<!-- Editor content area -->
	<div class="relative" style="min-height: {minHeight}">
		{#if currentMode === 'wysiwyg'}
			<div
				bind:this={editorElement}
				class="editor-content rich-content-safe prose dark:prose-invert max-w-none p-4 focus-within:outline-none"
				style="min-height: {minHeight}"
			></div>
		{:else}
			<textarea
				class="w-full p-4 bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 font-mono text-sm resize-y focus:outline-none"
				style="min-height: {minHeight}"
				aria-label={label}
				{placeholder}
				value={markdownText}
				oninput={handleMarkdownInput}></textarea>
		{/if}
	</div>

	<!-- Inline URL dialog (replaces window.prompt/alert) -->
	{#if activeDialog}
		<div
			class="fixed inset-0 bg-black/40 flex items-center justify-center z-50"
			role="presentation"
			onclick={(e) => {
				if (e.target === e.currentTarget) closeDialog();
			}}
		>
			<div
				bind:this={dialogRef}
				class="bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg shadow-xl w-full max-w-sm p-4 space-y-3"
				role="dialog"
				aria-modal="true"
				aria-labelledby="editor-dialog-title"
				tabindex="-1"
				onkeydown={handleDialogKeydown}
			>
				<h3 id="editor-dialog-title" class="text-sm font-semibold text-gray-900 dark:text-white">
					{activeDialog === 'link' ? 'Insert Link' : 'Insert Image'}
				</h3>
				<div>
					<label for="editor-dialog-url" class="text-xs text-gray-600 dark:text-gray-400">
						URL
					</label>
					<input
						id="editor-dialog-url"
						type="url"
						class="mt-1 block w-full px-3 py-2 text-sm bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 border border-gray-300 dark:border-gray-600 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
						placeholder={activeDialog === 'link'
							? 'https://example.com'
							: 'https://example.com/image.jpg'}
						bind:value={dialogInput}
						aria-invalid={dialogError ? 'true' : undefined}
						aria-describedby={dialogError ? 'editor-dialog-error' : undefined}
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								confirmDialog();
							}
						}}
					/>
					{#if dialogError}
						<p id="editor-dialog-error" class="mt-1 text-xs text-red-600 dark:text-red-400">
							{dialogError}
						</p>
					{/if}
				</div>
				<div class="flex justify-end gap-2">
					<button
						type="button"
						class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 transition-colors"
						onclick={closeDialog}
					>
						Cancel
					</button>
					<button
						type="button"
						class="px-3 py-1.5 text-sm font-medium rounded-md bg-primary-600 text-white hover:bg-primary-700 transition-colors"
						onclick={confirmDialog}
					>
						{activeDialog === 'link' ? 'Insert Link' : 'Insert Image'}
					</button>
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	.toolbar-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 1.75rem;
		height: 1.75rem;
		padding: 0 0.25rem;
		border-radius: 0.25rem;
		color: theme('colors.stone.600');
		transition: all 0.15s ease;
		cursor: pointer;
		border: none;
		background: transparent;
	}

	:global(.dark) .toolbar-btn {
		color: theme('colors.stone.400');
	}

	.toolbar-btn:hover {
		background-color: theme('colors.stone.200');
		color: theme('colors.stone.900');
	}

	:global(.dark) .toolbar-btn:hover {
		background-color: theme('colors.stone.700');
		color: theme('colors.stone.100');
	}

	.toolbar-btn.active {
		background-color: theme('colors.primary.100');
		color: theme('colors.primary.700');
	}

	:global(.dark) .toolbar-btn.active {
		background-color: theme('colors.primary.900');
		color: theme('colors.primary.300');
	}

	.toolbar-sep {
		display: inline-block;
		width: 1px;
		height: 1.25rem;
		margin: 0 0.25rem;
		background-color: theme('colors.stone.300');
	}

	:global(.dark) .toolbar-sep {
		background-color: theme('colors.stone.600');
	}

	/* TipTap editor styling */
	.editor-content :global(.tiptap) {
		outline: none;
		min-height: inherit;
	}

	.editor-content :global(.tiptap p.is-editor-empty:first-child::before) {
		content: attr(data-placeholder);
		float: left;
		color: theme('colors.stone.400');
		pointer-events: none;
		height: 0;
	}

	:global(.dark) .editor-content :global(.tiptap p.is-editor-empty:first-child::before) {
		color: theme('colors.stone.500');
	}

	/* Table styling */
	.editor-content :global(.tiptap table) {
		border-collapse: collapse;
		width: 100%;
		margin: 1rem 0;
	}

	.editor-content :global(.tiptap th),
	.editor-content :global(.tiptap td) {
		border: 1px solid theme('colors.stone.300');
		padding: 0.5rem;
		text-align: left;
	}

	:global(.dark) .editor-content :global(.tiptap th),
	:global(.dark) .editor-content :global(.tiptap td) {
		border-color: theme('colors.stone.600');
	}

	.editor-content :global(.tiptap th) {
		background-color: theme('colors.stone.100');
		font-weight: 600;
	}

	:global(.dark) .editor-content :global(.tiptap th) {
		background-color: theme('colors.stone.700');
	}
</style>
