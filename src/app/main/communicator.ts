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

export interface Counter {
  sector: Sector
  jobs: Job[]
}

export type CountersResponse = Counter[]

/**
 * @brief	ApiCommunicator used to make request to the API of the ServerEmulator
 */
class ApiCommunicator {
  /**
   * @brief	Fetches all the projects
   *
   * @return	{Promise<AxiosResponse<any>>}
   */
  async getAllCounters(): Promise<AxiosResponse<CountersResponse>> {
    const response = await axios.get(`http://localhost:8080/api/v1/counter`).catch((error) => {
      return error
    })

    if (response.message) throw response

    return response
  }

  /**
   * @brief	Accepts a url and an Object of query parameters. Formats and returns the new url
   *
   * @param	{String} url
   * @param	{Object} queryParams
   *
   * @return	{String}
   */
  _formatUrlWithQueryParams(url: string, queryParams: object): string {
    let params = new URLSearchParams()

    for (const [key, value] of Object.entries(queryParams)) {
      if (value) params.append(key, value)
    }

    const strParams = params.toString()

    if (strParams) url += `?${strParams}`

    return url
  }
}

export default new ApiCommunicator()
