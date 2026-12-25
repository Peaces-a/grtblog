<script lang="ts">
	import { get } from 'svelte/store';
	import PostDetail from '#lib/features/post/components/PostDetail.svelte';
	import { browser } from '$app/env';
	import { onMount } from 'svelte';
	import { postDetailCtx } from '#lib/features/post/context.ts';
	import { createPostLiveUpdate } from '#lib/features/post/live-update.ts';
	import { fetchContentMetrics } from '#lib/features/analytics/api.ts';
	import ContentViewTracker from '#lib/features/analytics/components/ContentViewTracker.svelte';
	import type { TrackViewResponse } from '#lib/features/analytics/types.ts';

	let { data } = $props();

	postDetailCtx.mountModelData(() => data.post ?? null);
	const { updateModelData } = postDetailCtx.useModelActions();
	const postIdStore = postDetailCtx.selectModelData((d) => d?.id ?? null);
	const contentHashStore = postDetailCtx.selectModelData((d) => d?.contentHash ?? null);
	let viewTrackReady = $state(false);

	$effect(() => {
		if (!browser) return;
		const postId = get(postIdStore);
		if (!postId) return;

		const liveUpdate = createPostLiveUpdate({
			getId: () => get(postIdStore),
			getContentHash: () => get(contentHashStore),
			updatePost: updateModelData
		});
		liveUpdate.start(postId);
		return () => liveUpdate.destroy();
	});

	onMount(async () => {
		const postId = get(postIdStore);
		if (!postId) {
			viewTrackReady = true;
			return;
		}
		try {
			const m = await fetchContentMetrics('article', postId);
			if (m) updateModelData((prev) => (prev ? { ...prev, metrics: m } : prev));
		} finally {
			// 等首次 metrics 请求完成后再上报浏览，避免竞态覆盖下面的乐观 +1。
			viewTrackReady = true;
		}
	});

	function handleViewTracked(result: TrackViewResponse | null | undefined) {
		if (!result?.queued) return;
		updateModelData((prev) => {
			if (!prev) return prev;
			return {
				...prev,
				metrics: {
					views: (prev.metrics?.views ?? 0) + 1,
					likes: prev.metrics?.likes ?? 0,
					comments: prev.metrics?.comments ?? 0
				}
			};
		});
	}
</script>

<PostDetail />
{#if viewTrackReady}
	<ContentViewTracker
		contentType="article"
		contentId={$postIdStore ?? 0}
		onTracked={handleViewTracked}
	/>
{/if}
