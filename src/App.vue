<template>
	<div class="bg-ctp-base text-ctp-text min-h-screen pb-36">
		<router-view />
	</div>

	<div class="fixed bottom-0 text-center w-screen bg-ctp-base p-2">
		<a class="text-ctp-red" href="https://sgenov.dev">About me</a>.
		Self hosted with <span> &#128421; </span> on my <a class="text-ctp-red"
			href="https://github.com/Michaelpalacce/HomeLab">Homelab</a>. See my other projects <a class="text-ctp-red"
			href="https://sgenov.dev/projects">here</a>.
	</div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'

export default defineComponent({
	name: 'App',
	components: {},
})
</script>

<style scoped></style>
