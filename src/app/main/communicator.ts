import axios, { type AxiosResponse } from 'axios'

export interface Sector {
  id: number
  hitCounter: number
  name: string
  slug: string
}

export interface Job {
  id: number
  hitCounter: number
  sectorId: number
  slug: string
  title: string
}

export interface Country {
  id: number
  hitCounter: number
  name: string
  code: string
}

export interface SectorCounter {
  sector: Sector
  jobs: Job[]
}

export type CountersResponse = {
  sectors: SectorCounter[]
  countries: Country[]
}

class ApiCommunicator {
  /**
   * @NOTE: This could have been a websocket, but it's extra work I don't want to do atm
   * @TODO: Yikes, hardcoded. Fix me :)
   */
  async getAllCounters(): Promise<AxiosResponse<CountersResponse>> {
    const response = await axios.get(`http://localhost:8080/api/v1/counter`).catch((error) => {
      return error
    })

    if (response.message) throw response

    return response
  }
}

export default new ApiCommunicator()
