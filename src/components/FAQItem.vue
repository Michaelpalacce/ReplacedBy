<template>
	<div class="bg-ctp-surface0 rounded-lg p-4 mb-4 shadow-md w-full text-center cursor-pointer" @click="toggleOpen">
		<h3 class="text-ctp-text text-xl font-semibold mb-2 flex justify-between items-center">
			{{ question }}
			<span :class="{ 'transform rotate-180': isOpen }" class="transition-transform duration-200">&#9660;</span>
		</h3>
		<p v-if="isOpen" class="text-ctp-subtext0 text-lg italic mt-2">
			{{ answer }}
			<a v-if="link" :href="link" target="_blank" class="text-ctp-blue hover:underline">{{
				linkText || 'Learn more'
			}}</a>
		</p>
	</div>
</template>

<script lang="ts">
export default {
	name: "FAQItem",
	props: {
		question: {
			required: true,
		},
		answer: {
			required: true,
		},
		link: {
			type: String,
			required: false,
		},
		linkText: {
			type: String,
			required: false,
		},
	},
	data() {
		return {
			isOpen: false,
		}
	},
	methods: {
		toggleOpen() {
			this.isOpen = !this.isOpen
		},
	},
}
</script>

<style scoped></style>
