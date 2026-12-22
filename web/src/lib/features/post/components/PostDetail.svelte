<script lang="ts">
	import StickyHeader from '#lib/ui/common/StickyHeader.svelte';
	import { postDetailCtx } from '#lib/features/post/context.ts';
	import { buildImageExtInfoState, imageExtInfoCtx } from '#lib/shared/markdown/image-ext-info.ts';
	import { extensionRefsCtx } from '#lib/shared/extensions/context.ts';
	import { hasPresentation } from '#lib/shared/extensions/effect-runtime.ts';
	import PostDetailHeader from './post-detail/PostDetailHeader.svelte';
	import PostDetailMain from './post-detail/PostDetailMain.svelte';
	import { detailHeroBgSrc } from '#lib/shared/stores/detailHeroBg.ts';
	import type { ExtensionResolvedRef } from '$shared/extensions';
	import { onDestroy } from 'svelte';

	let {
		preview = false,
		devExtensions = [],
		devReloadNonce = 0
	}: {
		preview?: boolean;
		devExtensions?: ExtensionResolvedRef[];
		devReloadNonce?: number;
	} = $props();

	const hasPostStore = postDetailCtx.selectModelData((data) => Boolean(data));
	const postIdStore = postDetailCtx.selectModelData((data) => data?.id);
	const postSlugStore = postDetailCtx.selectModelData((data) => data?.shortUrl ?? '');
	const postTitleStore = postDetailCtx.selectModelData((data) => data?.title ?? '');
	const postCoverStore = postDetailCtx.selectModelData((data) => data?.cover ?? '');
	const postShowCoverHeroStore = postDetailCtx.selectModelData((data) =>
		Boolean(data?.showCoverHero)
	);
	const heroEnabled = $derived(Boolean($postCoverStore && $postShowCoverHeroStore));
	const postExtensionsStore = postDetailCtx.selectModelData((data) => data?.extensions ?? [], {
		equals: (a, b) => a === b
	});
	const postExtInfoStore = postDetailCtx.selectModelData((data) => data?.extInfo ?? null, {
		equals: (a, b) => a === b
	});
	const postPresentationStore = postDetailCtx.selectModelData(
		(data) => data?.presentation ?? null,
		{
			equals: (a, b) => a === b
		}
	);
	let articleEl = $state<HTMLElement | null>(null);
	let heroEl = $state<HTMLElement | null>(null);
	let heroProgress = $state(0);
	const scopeId = $derived(`article-${$postIdStore ?? 'preview'}`);
	const devOverrides = $derived.by(() => {
		if (!preview || !devExtensions.length) return undefined;
		const map: Record<string, ExtensionResolvedRef> = {};
		for (const item of devExtensions) {
			if (item?.id) map[item.id] = item;
		}
		return map;
	});

	imageExtInfoCtx.mountModelData(() => buildImageExtInfoState($postExtInfoStore));
	extensionRefsCtx.mountModelData(() => ({
		contentType: preview ? 'preview' : 'article',
		contentId: $postIdStore,
		slug: $postSlugStore,
		title: $postTitleStore,
		extensions: $postExtensionsStore,
		allowClientResolve: preview,
		allowDevOverride: preview,
		devOverrides,
		devReloadNonce
	}));

	$effect(() => {
		detailHeroBgSrc.set(heroEnabled ? '' : $postCoverStore);
	});

	$effect(() => {
		if (!heroEnabled || !heroEl) {
			heroProgress = 0;
			return;
		}
		const el = heroEl;
		let raf = 0;
		const update = () => {
			const rect = el.getBoundingClientRect();
			const height = el.offsetHeight || 1;
			heroProgress = Math.min(1, Math.max(0, -rect.top / height));
		};
		const onScroll = () => {
			if (raf) return;
			raf = requestAnimationFrame(() => {
				raf = 0;
				update();
			});
		};
		update();
		window.addEventListener('scroll', onScroll, { passive: true });
		window.addEventListener('resize', onScroll);
		return () => {
			cancelAnimationFrame(raf);
			window.removeEventListener('scroll', onScroll);
			window.removeEventListener('resize', onScroll);
		};
	});
	onDestroy(() => detailHeroBgSrc.set(''));
</script>

{#if $hasPostStore}
	<StickyHeader title={$postTitleStore} showReadingSettings />

	<article bind:this={articleEl} data-content-scope={scopeId} class="article-enter space-y-10">
		{#if heroEnabled}
			<section
				bind:this={heroEl}
				class="article-cover-hero relative left-1/2 -mt-10 h-[60vh] min-h-[420px] max-h-[680px] w-screen -translate-x-1/2 overflow-hidden bg-ink-900 md:-mt-16"
				aria-label="文章封面"
			>
				<img
					src={$postCoverStore}
					alt=""
					class="absolute inset-0 h-full w-full scale-[1.02] object-cover"
					decoding="async"
					fetchpriority="high"
				/>
				<div
					class="pointer-events-none absolute inset-0 z-[1]"
					style={`backdrop-filter: blur(${2.5 + heroProgress * 12}px); -webkit-backdrop-filter: blur(${2.5 + heroProgress * 12}px); background: linear-gradient(to bottom, rgba(6,10,12,${0.18 + heroProgress * 0.28}) 0%, rgba(6,10,12,${0.30 + heroProgress * 0.28}) 55%, rgba(6,10,12,${0.52 + heroProgress * 0.24}) 100%);`}
				></div>
				<div
					class="pointer-events-none absolute inset-x-0 bottom-0 z-[2] h-24 bg-gradient-to-b from-transparent via-ink-50/80 to-ink-50 dark:via-ink-900/80 dark:to-ink-900"
				></div>
				<div
					class="relative z-[3] flex h-full items-center justify-center px-4 sm:px-6"
					style={`transform: translate3d(0, ${-24 - heroProgress * 150}px, 0);`}
				>
					<PostDetailHeader hero />
				</div>
			</section>
			<PostDetailMain />
		{:else}
			<PostDetailHeader />
			<PostDetailMain />
		{/if}
		{#if hasPresentation($postPresentationStore)}
			{#await import('#lib/shared/extensions/PageEffectHost.svelte') then { default: PageEffectHost }}
				<PageEffectHost presentation={$postPresentationStore} {articleEl} {scopeId} />
			{/await}
		{/if}
	</article>
{:else}
	<div class="py-24 text-center font-serif text-sm text-ink-400 italic">
		<p>请求的内容未能呈现。</p>
	</div>
{/if}
