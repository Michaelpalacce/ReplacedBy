<template>
  <h1 class="text-7xl text-center pt-20 pl-20 pr-20">
    Who has been replaced by AI/Automation/Robots?
  </h1>

  <p class="text-center pt-5 text-ctp-subtext0 text-xl">
    If you've been replaced by any of the above, share your story, add your voice. There is a form
    below.
  </p>
  <p class="text-center pt-5 pb-20 text-ctp-subtext1">
    This is a social experiment and a memorial of sorts, born from
    <a class="text-ctp-blue" href="https://garden.sgenov.dev/Automating-Into-Oblivion"
      >a thought I had</a
    >.
  </p>

  <CarouselComponent />
  <hr />
  <SectorsComponent :countersData="counters" />
  <hr class="p-5" />
  <MapComponent class="pb-5" :countriesData="countries" />
  <hr class="p-5 mt-10" />
  <PostSubmissionForm />
  <hr class="p-5 mt-10" />
  <FAQComponent />
</template>

<script lang="ts">
import CarouselComponent from '../../components/CarouselComponent.vue'
import MapComponent from '../../components/MapComponent.vue'
import SectorsComponent from '../../components/SectorsComponent.vue'
import FAQComponent from '../../components/FAQComponent.vue'
import PostSubmissionForm from '../../components/PostSubmissionForm.vue'
import api, * as communicator from '../../app/main/communicator'
import { type ExtendedCounter } from '../../app/main/interface'
import type { AxiosResponse } from 'axios'

export default {
  name: 'Home',
  components: {
    CarouselComponent,
    MapComponent,
    SectorsComponent,
    FAQComponent,
    PostSubmissionForm,
  },

  data() {
    return {
      counters: [] as ExtendedCounter[],
      countries: {} as {
        [key: string]: number
      },
    }
  },

  // mounted on mounting will fetch counters, then do so every 5 seconds
  async mounted() {
    this.refreshCounters()
    setInterval(this.refreshCounters, 5000)
  },

  methods: {
    // refreshCounters will get the counters from the API. Should ideally be called every few seconds and not constantly
    async refreshCounters() {
      let response: AxiosResponse<communicator.CountersResponse>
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
      responseData.forEach((c) => {
        this.countries[c.code] = c.hitCounter
      })
    },
    async updateSectors(newData: communicator.SectorCounter[]) {
      // Map for efficiency
      const oldSectorsMap = new Map(this.counters.map((c) => [c.sector.id, c]))

      this.counters = newData.map((newSector) => {
        const oldSector = oldSectorsMap.get(newSector.sector.id)
        const oldJobsMap = new Map(oldSector?.jobs.map((j) => [j.id, j]))

        const updatedJobs = newSector.jobs.map((newJob) => ({
          ...newJob,
          previousHit: oldJobsMap.get(newJob.id)?.hitCounter ?? 0,
        }))

        updatedJobs.sort((a, b) => b.hitCounter - a.hitCounter)

        const sectorTotal = updatedJobs.reduce((sum, job) => sum + job.hitCounter, 0)

        return {
          ...newSector,
          previousHit: oldSector?.sector.hitCounter ?? 0,
          jobs: updatedJobs,
          sectorTotalHits: sectorTotal,
        }
      })
    },
  },
}
</script>

<style scoped></style>
