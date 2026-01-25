import * as communicator from './communicator.ts'

// These are needed so we can show the counter counting up smoothly instead of from 0 every time.
export interface ExtendedJob extends communicator.Job {
  previousHit?: number
}

export interface ExtendedCounter extends Omit<communicator.SectorCounter, 'jobs'> {
  previousHit?: number
  jobs: ExtendedJob[]
  sectorTotalHits: number
}
