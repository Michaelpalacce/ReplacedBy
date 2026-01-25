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

//@TODO: FIX ME
const BASE_URL = 'http://localhost:8080/api/v1'

export interface PostPayload {
  name?: string
  countryId?: number
  sectorId: number
  jobId: number
  message?: string
  countryName?: string
  sectorName?: string
  jobTitle?: string
}

class ApiCommunicator {
  async getAllCounters(): Promise<AxiosResponse<CountersResponse>> {
    const response = await axios.get(`${BASE_URL}/counter`).catch((error) => {
      return error
    })

    if (response.message) throw response

    return response
  }

  async createPost(post: PostPayload): Promise<AxiosResponse<any>> {
    const response = await axios.post(`${BASE_URL}/posts`, post).catch((error) => {
      return error
    })

    if (response.message) throw response

    return response
  }
  async getApprovedPosts(page: number, limit: number): Promise<AxiosResponse<any>> {
    const response = await axios
      .get(`${BASE_URL}/posts/approved?page=${page}&limit=${limit}`)
      .catch((error) => {
        return error
      })

    if (response.message) throw response

    return response
  }
}

export default new ApiCommunicator()
