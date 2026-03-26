const BASE = '/api'

export async function getPackSizes(): Promise<number[]> {
  const res = await fetch(`${BASE}/packs`)
  const data = await res.json()
  return data.sizes
}

export async function setPackSizes(sizes: number[]): Promise<number[]> {
  const res = await fetch(`${BASE}/packs`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ sizes }),
  })
  if (!res.ok) {
    const err = await res.json()
    throw new Error(err.error)
  }
  const data = await res.json()
  return data.sizes
}

export async function calculatePacks(
  items: number
): Promise<Record<string, number>> {
  const res = await fetch(`${BASE}/calculate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ items }),
  })
  if (!res.ok) {
    const err = await res.json()
    throw new Error(err.error)
  }
  const data = await res.json()
  return data.packs
}
