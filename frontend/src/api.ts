import type { VerdictResponse } from './types'

const API_BASE_URL = 'http://localhost:8080/api'

export async function fetchVerdict(days: number): Promise<VerdictResponse> {
  const url = `${API_BASE_URL}/verdict?days_since_incident=${days}`
  const res = await fetch(url)
  
  if (!res.ok) {
    throw new Error(`server returned error: ${res.statusText}`)
  }

  return res.json()
}
