<template>
	<p class="text-center text-6xl">Frequently Asked Questions</p>
	<div class="flex flex-col items-center p-5">
		<div class="w-3/4">
			<FAQItem question="How long will you keep this up?" answer="At least 2 years." />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Is there a roadmap?" answer="Yeah, check the "
				link="https://github.com/Michaelpalacce/ReplacedBy?tab=readme-ov-file#Roadmap" linkText="repo" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Will you share updates?"
				answer="Yeah I plan to make a monthly with how the landscape has changed!" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Is there any data pre-seeded." answer="Yes. I went through recent news of layoffs and added ones that I
			deemed relevant." link="https://github.com/Michaelpalacce/ReplacedBy?tab=readme-ov-file#sources"
				linkText="Sources" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Where can I find the source code for this?" answer="Check my github: "
				link="https://github.com/Michaelpalacce/ReplacedBy" linkText="here" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Where is it hosted?"
				answer="At home in my HomeLab. If my ISP is ok with random traffic coming my way, we shouldn't have anything to worry about."
				link="https://github.com/Michaelpalacce/HomeLab" linkText="Link" />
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

			<FAQItem
				question="I am blocked and can't access this website, (but I am reading the source and found this FAQ), why?"
				answer="If you are
			anywhere in China or Russia, you are geo blocked on my router level. False positives exist, send a support ticket to unifi.
			Sorry!" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Is my post going to be shown?" answer="It's a manual approval process... I will periodically check what is available
			and approve it. Will not accept any profanity, hate, self-promotion, unethical comments, etc. Be a nice person with normal
			morals." />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Do you hate AI"
				answer="No. But I have some thoughts about AI. You can read it over at my garden."
				link="https://garden.sgenov.dev/#thoughts" , linkText="Garden Link" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Weird carousel brother." answer="Yep." />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="Design is horrible, help." answer="Designer 404. (That being said if you are a designer and want to
			contribute, you will get a shoutout!)" />
			<hr class="border-ctp-surface1 mb-4 w-full" />

			<FAQItem question="I love AI, this site is the opposite of smart."
				answer="Here's an educational video for you."
				link="https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=RDdQw4w9WgXcQ&start_radio=1" ,
				linkText="Video" />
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
