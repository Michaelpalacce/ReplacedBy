<template>
	<MapChart :data="data">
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
			data: {
				BG: 123
			}
		}
	}
}
</script>

<style scoped></style>
