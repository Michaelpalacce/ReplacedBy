<template>
	<!-- This was AI Generated due to sleep deprivation -->
	<div class="max-w-md mx-auto p-6 bg-ctp-surface0 rounded-lg shadow-md mb-8">
		<h2 class="text-2xl font-bold text-ctp-text mb-4 text-center">Have you been replaced?</h2>
		<form @submit.prevent="submitPost">
			<div class="mb-4">
				<label for="personName" class="block text-ctp-text text-sm font-bold mb-2">Person Name
					(Optional):</label>
				<input type="text" id="personName" v-model="post.name"
					class="shadow appearance-none border rounded w-full py-2 px-3 text-ctp-text leading-tight focus:outline-none focus:shadow-outline bg-ctp-base border-ctp-surface1" />
			</div>

			<div class="mb-4">
				<label for="country" class="block text-ctp-text text-sm font-bold mb-2">Country (Optional):</label>
				<select id="country" v-model="post.countryId"
					class="shadow appearance-none border rounded w-full py-2 px-3 text-ctp-text leading-tight focus:outline-none focus:shadow-outline bg-ctp-base border-ctp-surface1">
					<option value="">Select a Country</option>
					<option v-for="country in counters.countries" :key="country.id" :value="country.id">
						{{ country.name }}
					</option>
				</select>
			</div>

			<div class="mb-4">
				<label for="sector" class="block text-ctp-text text-sm font-bold mb-2">Sector:</label>
				<select id="sector" v-model="post.sectorId" required @change="post.jobId = undefined"
					class="shadow appearance-none border rounded w-full py-2 px-3 text-ctp-text leading-tight focus:outline-none focus:shadow-outline bg-ctp-base border-ctp-surface1">
					<option value="">Select a Sector</option>
					<option v-for="sector in filteredSectors" :key="sector.id" :value="sector.id">
						{{ sector.name }}
					</option>
				</select>
			</div>

			<div class="mb-4">
				<label for="job" class="block text-ctp-text text-sm font-bold mb-2">Job:</label>
				<select id="job" v-model="post.jobId" required
					class="shadow appearance-none border rounded w-full py-2 px-3 text-ctp-text leading-tight focus:outline-none focus:shadow-outline bg-ctp-base border-ctp-surface1">
					<option value="">Select a Job</option>
					<option v-for="job in filteredJobs" :key="job.id" :value="job.id">
						{{ job.title }}
					</option>
				</select>
			</div>

			<div class="mb-6">
				<label for="message" class="block text-ctp-text text-sm font-bold mb-2">Message Max 100 Characters
					(Optional):</label>
				<textarea id="message" v-model="post.message" @input="validateMessage" rows="4"
					class="shadow appearance-none border rounded w-full py-2 px-3 text-ctp-text leading-tight focus:outline-none focus:shadow-outline bg-ctp-base border-ctp-surface1"></textarea>
				<p v-if="messageError" class="text-ctp-red text-xs italic mt-2">{{ messageError }}</p>
			</div>

			<div class="flex items-center justify-between">
				<button type="submit"
					class="bg-ctp-blue hover:bg-ctp-mauve text-ctp-base font-bold py-2 px-4 rounded focus:outline-none focus:shadow-outline">
					I've Been Replaced
				</button>
			</div>
		</form>
	</div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'
import api, {
	type Country,
	type SectorCounter,
	type PostPayload,
} from '../app/main/communicator'

interface CountersData {
	countries: Country[]
	sectors: SectorCounter[]
}

export default defineComponent({
	name: 'PostSubmissionForm',
	data() {
		return {
			post: {
				name: "",
				countryId: undefined,
				sectorId: undefined,
				jobId: undefined,
				message: "",
			} as unknown as PostPayload,
			messageError: "",
			counters: { countries: [], sectors: [] } as CountersData,
		}
	},
	computed: {
		filteredSectors() {
			return this.counters.sectors.map((sc) => sc.sector)
		},
		filteredJobs() {
			const selectedSectorId = this.post.sectorId
			if (!selectedSectorId) {
				return []
			}
			const selectedSectorCounter = this.counters.sectors.find(
				(sc) => sc.sector.id === selectedSectorId,
			)
			if (!selectedSectorCounter) {
				return []
			}
			return selectedSectorCounter.jobs
		},
	},
	async mounted() {
		await this.fetchCounters()
	},
	methods: {
		async fetchCounters() {
			try {
				const response = await api.getAllCounters()
				const responseData = response.data

				this.counters.countries = responseData.countries
				this.counters.sectors = responseData.sectors
			} catch (error) {
				console.error('Error fetching counters:', error)
			}
		},
		validateMessage() {
			const regex = /^[a-zA-Z0-9,.!?\s]*$/
			if (this.post.message && !regex.test(this.post.message)) {
				this.messageError =
					'Only letters, numbers, commas, periods, question marks, and exclamation marks are allowed.'
			} else {
				this.messageError = ''
			}
		},
		async submitPost() {
			this.validateMessage()
			if (this.messageError) {
				return
			}

			try {
				const response = await api.createPost(this.post)
				if (response.status === 201) {
					alert('Post submitted successfully!')
					this.post = {
						name: '',
						countryId: undefined,
						sectorId: -1,
						jobId: -1,
						message: '',
					}
				} else {
					alert(`Failed to submit post: ${response.statusText}`)
				}
			} catch (error: any) {
				console.error('Error submitting post:', error)
				alert(`An error occurred while submitting the post. ${error?.response?.data?.error}`,)
			}
		},
	},
})
</script>

<style scoped></style>
