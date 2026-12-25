<script lang="ts">
	import QueryRoot from '#lib/ui/common/QueryRoot.svelte';
	import type { TrackViewContentType, TrackViewResponse } from '#lib/features/analytics/types.ts';

	interface Props {
		contentType: TrackViewContentType;
		contentId: number;
		onTracked?: (result: TrackViewResponse | null | undefined) => void;
	}

	let { contentType, contentId, onTracked }: Props = $props();
</script>

{#snippet fallback()}
	<span class="hidden" aria-hidden="true"></span>
{/snippet}

	<QueryRoot
		loader={() => import('#lib/features/analytics/components/ContentViewTrackerClient.svelte')}
		loaderProps={{ contentType, contentId, onTracked }}
		{fallback}
	/>
