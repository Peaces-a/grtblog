<script lang="ts">
	import { resolvePath } from '#lib/shared/utils/resolve-path.ts';
	import { postDetailCtx } from '#lib/features/post/context.ts';
	import { sameMetrics } from './selector-equals';
	import { formatDateCN, isDifferentDay } from '#lib/shared/utils/date.ts';
	import { calculateReadingTime, formatReadingTime } from '#lib/shared/utils/reading-time.ts';
	import { ArrowLeft, Calendar, Clock } from 'lucide-svelte';
	import Button from '#lib/ui/primitives/button/Button.svelte';
	import Badge from '#lib/ui/primitives/badge/Badge.svelte';
	import ContentLikeButton from '#lib/features/analytics/components/ContentLikeButton.svelte';
	import TagList from '#lib/features/tag/components/TagList.svelte';
	import { buildCategoryPath } from '#lib/shared/utils/content-path.ts';
	import { RollingNumber } from '#lib/ui/animation/index.ts';
	import ReadingSettings from '#lib/features/reading/components/ReadingSettings.svelte';

	let { hero = false }: { hero?: boolean } = $props();

	const titleStore = postDetailCtx.selectModelData((data) => data?.title ?? '');
	const postIdStore = postDetailCtx.selectModelData((data) => data?.id ?? 0);
	const createdAtStore = postDetailCtx.selectModelData((data) => data?.createdAt ?? '');
	const contentUpdatedAtStore = postDetailCtx.selectModelData(
		(data) => data?.contentUpdatedAt ?? ''
	);
	const contentStore = postDetailCtx.selectModelData((data) => data?.content ?? '');
	const showUpdated = $derived(isDifferentDay($createdAtStore, $contentUpdatedAtStore));
	const isHotStore = postDetailCtx.selectModelData((data) => data?.isHot ?? false);
	const metricsStore = postDetailCtx.selectModelData((data) => data?.metrics ?? null, {
		equals: sameMetrics
	});
	const tagsStore = postDetailCtx.selectModelData((data) => data?.tags ?? []);
	const categoryNameStore = postDetailCtx.selectModelData((data) => data?.categoryName ?? '');
	const categoryShortUrlStore = postDetailCtx.selectModelData(
		(data) => data?.categoryShortUrl ?? ''
	);
	const categoryLabelStore = $derived.by(() => {
		const categoryName = ($categoryNameStore || '').trim();
		return categoryName || '未分类';
	});
	const readingTime = $derived(calculateReadingTime($contentStore));

	function goBack() {
		history.back();
	}
</script>

{#snippet backContent()}
	<ArrowLeft size={14} class="group-hover:-translate-x-1 transition-transform" />
	<span>返回</span>
{/snippet}

<header class={hero ? 'mx-auto max-w-3xl space-y-5 text-center text-white' : 'max-w-4xl space-y-6'}>
	{#if !hero}
		<div class="flex items-center gap-4">
			<Button
				variant="ghost"
				class="!h-auto !p-0 font-mono text-micro font-semibold tracking-[0.2em] text-ink-400 uppercase hover:!bg-transparent hover:text-ink-900 group"
				onclick={goBack}
				content={backContent}
			/>
			<div class="h-px w-6 bg-ink-200/50 dark:bg-ink-800/50"></div>
		</div>
	{/if}

	<div class="space-y-4">
		<div class={hero ? 'flex items-center justify-center gap-3' : 'flex items-center gap-3'}>
			<Badge
				variant="soft"
				class={hero ? '!border-white/25 !bg-white/15 !text-white' : ''}
			>文章</Badge>
			{#if $categoryShortUrlStore}
				<a
					href={resolvePath(buildCategoryPath($categoryShortUrlStore))}
					class={hero
						? 'font-mono text-micro tracking-[0.3em] text-white/80 uppercase transition-colors hover:text-white'
						: 'font-mono text-micro tracking-[0.3em] text-ink-400 uppercase hover:text-jade-600 dark:hover:text-jade-400 transition-colors'}
				>
					{categoryLabelStore}
				</a>
			{:else}
				<span
					class={hero
						? 'font-mono text-micro tracking-[0.3em] text-white/80 uppercase'
						: 'font-mono text-micro tracking-[0.3em] text-ink-400 uppercase'}
					>{categoryLabelStore}</span
				>
			{/if}
		</div>

		<h1
			class={hero
				? 'font-serif text-3xl leading-[1.25] font-medium tracking-tight text-white drop-shadow-[0_2px_18px_rgba(0,0,0,0.45)] md:text-4xl lg:text-5xl'
				: 'font-serif text-2xl leading-[1.2] font-medium tracking-tight text-ink-950 md:text-3xl lg:text-4xl dark:text-ink-50'}
		>
			{$titleStore}
		</h1>

		<div class="flex flex-col gap-4">
			<div
				class={hero
					? 'flex flex-wrap items-center justify-center gap-5 font-mono text-micro tracking-widest text-white/80 uppercase'
					: 'flex flex-wrap items-center gap-5 font-mono text-micro tracking-widest text-ink-400 uppercase'}
			>
				{#if $isHotStore}
					{#snippet hotIcon()}
						<svg
							xmlns="http://www.w3.org/2000/svg"
							viewBox="0 0 256 256"
							class="size-4 text-cinnabar-500"
							fill="currentColor"
							aria-hidden="true"
						>
							<path
								d="M143.38 17.85a8 8 0 0 0-12.63 3.41l-22 60.41l-24.16-23.41a8 8 0 0 0-11.93.89C51 87.53 40 116.08 40 144a88 88 0 0 0 176 0c0-59.45-50.79-108-72.62-126.15m40.51 135.49a57.6 57.6 0 0 1-46.56 46.55a7.7 7.7 0 0 1-1.33.11a8 8 0 0 1-1.32-15.89c16.57-2.79 30.63-16.85 33.44-33.45a8 8 0 0 1 15.78 2.68Z"
							/>
						</svg>
					{/snippet}
					<Badge
						variant="soft"
						class="!border-cinnabar-500/20 !bg-cinnabar-500/5 !text-cinnabar-600 dark:!text-cinnabar-400"
						icon={hotIcon}
					>
						热门
					</Badge>
				{/if}
				<span class="flex items-center gap-1.5">
					<Calendar size={12} />
					{formatDateCN($createdAtStore)}{#if showUpdated}<span
							class={hero ? 'text-white/55' : 'text-ink-400/70'}
							>（更新于 {formatDateCN($contentUpdatedAtStore)}）</span
						>{/if}
				</span>
				<span class="flex items-center gap-1.5"
					><Clock size={12} /> {formatReadingTime(readingTime)}</span
				>
				<span class="flex items-center gap-1.5"
					>浏览 <RollingNumber value={$metricsStore?.views ?? 0} /></span
				>
				<span aria-hidden="true" class="opacity-40">·</span>
				<ContentLikeButton
					contentType="article"
					contentId={$postIdStore}
					likes={$metricsStore?.likes ?? 0}
					className="inline-flex items-center gap-1.5"
				/>
				<span aria-hidden="true" class="opacity-40">·</span>
				<span class="flex items-center gap-1.5"
					>评论 <RollingNumber value={$metricsStore?.comments ?? 0} /></span
				>
				{#if !hero}
					<ReadingSettings class="sm:ml-auto" />
				{/if}
			</div>

			{#if hero}
				<div class="flex justify-center">
					<Button
						variant="ghost"
						class="!h-auto !p-0 font-mono text-micro font-semibold tracking-[0.2em] text-white/75 uppercase hover:!bg-transparent hover:!text-white group"
						onclick={goBack}
						content={backContent}
					/>
				</div>
			{/if}

			<div
				class={hero
					? 'flex justify-center [&_button]:!border-white/20 [&_button]:!bg-white/10 [&_button]:!text-white/85 [&_span]:!text-white/85 [&_svg]:!text-white/70'
					: ''}
			>
				<TagList tags={$tagsStore} />
			</div>
		</div>
	</div>
</header>
