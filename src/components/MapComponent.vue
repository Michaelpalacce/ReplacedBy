<template>
	<MapChart :data="countriesData" :baseColor="baseColor">
		<WorldMap />
	</MapChart>
</template>

<script lang="ts">
import { MapChart, WorldMap } from 'vue3-map-chart'

export default {
	name: "MapComponent",
	components: { WorldMap, MapChart },
	data: function () {
		return {
			baseColor: "#f38ba8"
		}
	},
	props: {
		countriesData: {},
	}
}
</script>

<style scoped></style>
