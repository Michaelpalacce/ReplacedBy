<template>
	<!-- This needs better styling -->
	<div v-for="counter in counters">
		<CountUp :key="counter.sector.id" :startVal="counter.previousHit || 0" class="text-ctp-text"
			:options="{ prefix: `${counter.sector.name}: ` }" :endVal="counter.sector.hitCounter" :duration="2" />
		<div v-for="job in counter.jobs">
			<CountUp :key="job.id" :startVal="job.previousHit || 0" class="text-ctp-text"
				:options="{ prefix: `${job.title}: ` }" :endVal="job.hitCounter" :duration="2" />
		</div>

		<br>
		<br>
	</div>
</template>

<script lang="ts">
import CountUp from 'vue-countup-v3'
import api, * as communicator from '../../app/main/communicator'

// ExtendedCounter is needed since we want to have `previousHit`. This means on update, counters don't count up from 0
interface ExtendedJob extends communicator.Job {
	previousHit?: number;
}

interface ExtendedCounter extends Omit<communicator.Counter, 'jobs'> {
	previousHit?: number;
	jobs: ExtendedJob[];
}

export default {
	name: 'Home',
	components: { CountUp },

	data() {
		return {
			counters: [] as ExtendedCounter[]
		}
	},

	async mounted() {
		// This will immediately fetch them
		this.refreshCounters();

		// Then fetch them every n seconds
		setInterval(this.refreshCounters, 5000);
	},

	methods: {
		// refreshCounters is used to get the data of all counters for sectors and jobs 
		async refreshCounters() {
			try {
				const response = await api.getAllCounters();
				const newData: communicator.Counter[] = response.data;

				this.counters = newData.map((newSector) => {
					const oldSector = this.counters.find(c => c.sector.id === newSector.sector.id);

					const updatedJobs = newSector.jobs.map((newJob) => {
						const oldJob = oldSector?.jobs.find(j => j.id === newJob.id);

						return {
							...newJob,
							previousHit: oldJob ? oldJob.hitCounter : 0
						} as ExtendedJob;
					});

					return {
						...newSector,
						previousHit: oldSector ? oldSector.sector.hitCounter : 0,
						jobs: updatedJobs
					} as ExtendedCounter;
				});
			} catch (error) {
				console.error("Failed to load counters:", error);
			}
		}
	}
}
</script>
