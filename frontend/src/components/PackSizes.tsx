import { useState, useEffect } from 'react'
import { getPackSizes, setPackSizes } from '../api'

interface Props {
  onSizesChange: () => void
}

export default function PackSizes({ onSizesChange }: Props) {
  const [sizes, setSizes] = useState<number[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  useEffect(() => {
    loadSizes()
  }, [])

  async function loadSizes() {
    try {
      const data = await getPackSizes()
      setSizes(data)
    } catch {
      setError('Failed to load pack sizes')
    } finally {
      setLoading(false)
    }
  }

  function handleChange(index: number, value: string) {
    const num = parseInt(value, 10)
    if (isNaN(num)) return
    const updated = [...sizes]
    updated[index] = num
    setSizes(updated)
  }

  function addSize() {
    setSizes([...sizes, 0])
  }

  function removeSize(index: number) {
    setSizes(sizes.filter((_, i) => i !== index))
  }

  async function handleSubmit() {
    setError('')
    setSuccess('')
    const filtered = sizes.filter((s) => s > 0)
    if (filtered.length === 0) {
      setError('Add at least one positive pack size')
      return
    }
    try {
      const updated = await setPackSizes(filtered)
      setSizes(updated)
      setSuccess('Pack sizes updated')
      onSizesChange()
      setTimeout(() => setSuccess(''), 2000)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to update')
    }
  }

  if (loading) return <div className="card">Loading...</div>

  return (
    <div className="card">
      <h2>Pack Sizes</h2>
      <div className="sizes-list">
        {sizes.map((size, i) => (
          <div key={i} className="size-row">
            <input
              type="number"
              min="1"
              value={size}
              onChange={(e) => handleChange(i, e.target.value)}
            />
            <button className="btn-remove" onClick={() => removeSize(i)}>
              Remove
            </button>
          </div>
        ))}
      </div>
      <div className="size-actions">
        <button className="btn-secondary" onClick={addSize}>
          Add Size
        </button>
        <button className="btn-primary" onClick={handleSubmit}>
          Submit pack sizes change
        </button>
      </div>
      {error && <p className="msg-error">{error}</p>}
      {success && <p className="msg-success">{success}</p>}
    </div>
  )
}
