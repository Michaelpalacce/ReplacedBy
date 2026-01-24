<template>
	<MapComponent :countriesData="countries" />
	<!-- @TODO: Maybe should be moved to separate components... can't be bothered at the moment-->
	<div class="flex flex-col items-center p-8 min-h-screen">
		<div class="w-full max-w-6xl">
			<div class="w-full max-w-6xl text-center mb-8">
				<h2 class="text-4xl font-bold text-ctp-text">Total Replacements</h2>
				<CountUp :startVal="previousTotalReplacements" :endVal="totalReplacements" :duration="2"
					class="text-6xl font-bold text-ctp-red" />
			</div>

			<transition-group tag="div" name="card-shuffle" class="flex flex-wrap -mx-4"
				:class="{ 'instant-move': isCollapsing }">
				<div v-for="counter in orderedSectorCounters" :key="counter.sector.id" class="card-container px-4"
					:class="getCardWidthClass(counter.sector.id)">
					<div @click="toggleMaximize(counter.sector.id)"
						class="card bg-ctp-surface0 rounded-xl shadow-lg shadow-ctp-crust mb-8 cursor-pointer flex flex-col">
						<div class="p-4 flex flex-col justify-center items-center min-h-20">
							<h2 class="text-ctp-text text-xl font-semibold">{{ counter.sector.name }}</h2>
							<CountUp :startVal="counter.previousHit || 0" class="text-ctp-red text-3xl font-bold"
								:endVal="counter.sector.hitCounter" :duration="2" />
						</div>

						<transition name="expand">
							<div v-if="counter.sector.id === maximizedSectorId" class="job-details overflow-hidden">
								<div class="p-4 border-t-2 border-ctp-surface1">
									<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
										<div v-for="job in counter.jobs" :key="job.id"
											class="bg-ctp-surface1 p-4 rounded-lg shadow-md">
											<h3 class="text-ctp-text text-lg font-semibold text-center">
												{{ job.title }}
											</h3>
											<CountUp :startVal="job.previousHit || 0"
												class="text-ctp-red text-2xl font-bold text-center block"
												:endVal="job.hitCounter" :duration="2" />
											<div class="w-full h-4 bg-ctp-surface2 rounded-full overflow-hidden mt-2">
												<div class="h-full bg-ctp-red rounded-full" :style="{
													width: getPercentage(job.hitCounter, counter.sectorTotalHits) + '%',
												}"></div>
											</div>
										</div>
									</div>
								</div>
							</div>
						</transition>
					</div>
				</div>
			</transition-group>
		</div>
	</div>
	<!-- @WARN: Personally, I don't think this is enough divs added to the pyramid. -->
</template>

<script lang="ts">
import CountUp from 'vue-countup-v3'
import MapComponent from '../../components/MapComponent.vue'
import api, * as communicator from '../../app/main/communicator'
import type { AxiosResponse } from 'axios'

// These are needed so we can show the counter counting up smoothly instead of from 0 every time.
interface ExtendedJob extends communicator.Job {
	previousHit?: number
}

interface ExtendedCounter extends Omit<communicator.SectorCounter, 'jobs'> {
	previousHit?: number
	jobs: ExtendedJob[]
	sectorTotalHits: number
}

export default {
	name: 'Home',
	components: { CountUp, MapComponent },

	data() {
		return {
			counters: [] as ExtendedCounter[],
			maximizedSectorId: null as number | null,
			isCollapsing: false,
			countries: {} as {
				[key: string]: number
			}
		}
	},

	computed: {
		// orderedSectorCounters will push maximizedSectorId counter to the top if one exists, otherwise, sort normally
		orderedSectorCounters(): ExtendedCounter[] {
			return [...this.counters].sort((a, b) => {
				if (this.maximizedSectorId !== null) {
					if (a.sector.id === this.maximizedSectorId) return -1;
					if (b.sector.id === this.maximizedSectorId) return 1;
				}

				return b.sector.hitCounter - a.sector.hitCounter;
			})
		},

		totalReplacements(): number {
			return this.counters.reduce((total, counter) => total + counter.sector.hitCounter, 0)
		},

		previousTotalReplacements(): number {
			return this.counters.reduce((total, counter) => total + (counter.previousHit || 0), 0)
		},
	},

	// mounted on mounting will fetch counters, then do so every 5 seconds
	async mounted() {
		this.refreshCounters()
		setInterval(this.refreshCounters, 5000)
	},

	methods: {
		// getCardWidthClass is used in conjunction with the toggleMaximize. It is responsible for making the width of the card full,
		// essentially maximizing it.
		getCardWidthClass(sectorId: number) {
			if (this.maximizedSectorId !== null) {
				return sectorId === this.maximizedSectorId ? 'w-full' : 'w-full md:w-1/2 lg:w-1/3'
			}
			return 'w-full md:w-1/2 lg:w-1/3'
		},
		// refreshCounters will get the counters from the API. Should ideally be called every few seconds and not constantly
		async refreshCounters() {
			let response: AxiosResponse<communicator.CountersResponse>;
			try {
				response = await api.getAllCounters()
			} catch (error) {
				console.error('Failed to load counters:', error)
				return
			}

			const responseData = response.data

			this.updateSectors(responseData.sectors) // async
			this.updateCountries(responseData.countries) // async
		},
		async updateCountries(responseData: communicator.Country[]) {
			responseData.forEach(c => {
				this.countries[c.code] = c.hitCounter
			})
		},
		async updateSectors(newData: communicator.SectorCounter[]) {
			// Map for efficiency
			const oldSectorsMap = new Map(this.counters.map(c => [c.sector.id, c]));

			this.counters = newData.map((newSector) => {
				const oldSector = oldSectorsMap.get(newSector.sector.id);
				const oldJobsMap = new Map(oldSector?.jobs.map(j => [j.id, j]));

				const updatedJobs = newSector.jobs.map((newJob) => ({
					...newJob,
					previousHit: oldJobsMap.get(newJob.id)?.hitCounter ?? 0
				}));

				updatedJobs.sort((a, b) => b.hitCounter - a.hitCounter);

				const sectorTotal = updatedJobs.reduce((sum, job) => sum + job.hitCounter, 0);

				return {
					...newSector,
					previousHit: oldSector?.sector.hitCounter ?? 0,
					jobs: updatedJobs,
					sectorTotalHits: sectorTotal,
				};
			});
		},
		// toggleMaximize does stuff
		toggleMaximize(sectorId: number) {
			const isClosing = this.maximizedSectorId === sectorId;
			const isSwapping = this.maximizedSectorId !== null && !isClosing;

			// This closes or starts teh transition
			if (isClosing || isSwapping) {
				this.isCollapsing = true;
				this.maximizedSectorId = null;
			}

			// Transitioning
			if (isSwapping) {
				setTimeout(() => {
					this.maximizedSectorId = sectorId;
					this.isCollapsing = false;
				}, 50);
			} else if (!isClosing) {
				// Expanding
				this.maximizedSectorId = sectorId;
			} else {
				// Closing
				setTimeout(() => (this.isCollapsing = false), 50);
			}
		},
		// getPercentage will retunr the current job percentage of the total sector count
		getPercentage(jobHits: number, totalHits: number): number {
			if (totalHits === 0) return 0
			return (jobHits / totalHits) * 100
		},
	},
}
</script>

<style scoped>
/* Magic, I hate this */
.card-container {
	flex-shrink: 0;
	transition: width 0.5s ease-in-out;
}

.card {
	transition: all 0.5s ease-in-out;
}

/* VueJS Transition groups: https://vuejs.org/guide/built-ins/transition-group */

/* card-shuffle transition group */

.card-shuffle-move {
	transition: transform 0.2s cubic-bezier(0.55, 0, 0.1, 1);
}

.instant-move .card-container,
.instant-move .card-shuffle-move,
.instant-move .card {
	transition-duration: 0s;
	transition-delay: 0s;
}

/* expand transition group */

.expand-enter-active {
	transition:
		max-height 0.4s ease-in-out 500ms,
		opacity 0.3s ease-in-out 500ms;
	overflow: hidden;
}

.expand-enter-from {
	max-height: 0;
	opacity: 0;
}

.expand-enter-to {
	max-height: 1000px;
	opacity: 1;
}

.expand-leave-active {
	transition-duration: 0s;
}

.expand-leave-to {
	max-height: 0;
	opacity: 0;
	overflow: hidden;
}
</style>
