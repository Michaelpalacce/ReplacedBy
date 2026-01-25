<template>
	<p class="text-center text-6xl">Frequently Asked Questions</p>
	<div class="flex flex-col items-center p-5">
		<div class="w-3/4">
			<FAQItem question="Where can I find the source code for this?" answer="Check my github: "
				link="https://github.com/Michaelpalacce/ReplacedBy" linkText="here" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Where is it hosted?" answer="At home in my"
				link="https://github.com/Michaelpalacce/HomeLab" linkText="HomeLab" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Who can vote?" answer="Pretty much anyone. The posts are not verified and they will increment the counters.
			If you want to be malicious, you can, but please don't. There are basic protections in place to deter such activity, but they
			are not foolproof. If I deem it necessary I can rollback the database and implement user authentication via google, but I don't
			want to." />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="I want to share my story but I can't submit because of 429 error." answer="You may be behind a CG-NAT or
			alternatively there have been many submissions from that IP. How many? More than 1 per 10 seconds. Alternatively, you are being
			naughty." />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Is my post going to be shown?" answer="It's a manual approval process... I will periodically check what is available
			and approve it." />
			<hr class="border-ctp-surface1 mb-4 w-full" />


			<FAQItem question="Weird carousel brother." answer="Yep." />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Design is horrible, help." answer="Designer 404." />
			<hr class="border-ctp-surface1 mb-4 w-full" />
		</div>
	</div>
</template>

<script lang="ts">
import FAQItem from './FAQItem.vue'

export default {
	name: 'FAQComponent',
	components: {
		FAQItem,
	},
}
</script>

<style scoped></style>
