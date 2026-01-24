<template>
	<!-- This needs better styling -->
	<div v-for="counter in counters">
		<CountUp :key="counter.sector.id" :startVal="counter.previousHit || 0" class="text-ctp-text"
			:options="{ prefix: `${counter.sector.name}: ` }" :endVal="counter.sector.hitCounter" :duration="2" />
	</div>
</template>

<script lang="ts">
import CountUp from 'vue-countup-v3'
import api, * as communicator from '../../app/main/communicator'

// ExtendedCounter is needed since we want to have `previousHit`. This means on update, counters don't count up from 0
interface ExtendedCounter extends communicator.Counter {
	previousHit?: number;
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
				const newData = response.data;

				this.counters = newData.map((newItem: communicator.Counter) => {
					const existing = this.counters.find(c => c.sector.id === newItem.sector.id);

					return {
						...newItem,
						previousHit: existing ? existing.sector.hitCounter : 0
					};
				});
			} catch (error) {
				console.error("Failed to load counters:", error);
			}

		}
	}
}
</script>
