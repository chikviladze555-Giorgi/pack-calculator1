import { useState } from 'react'
import { calculatePacks } from '../api'

interface Props {
  refreshKey: number
}

export default function Calculator({ refreshKey: _refreshKey }: Props) {
  const [items, setItems] = useState('')
  const [result, setResult] = useState<Record<string, number> | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleCalculate() {
    setError('')
    setResult(null)
    const num = parseInt(items, 10)
    if (isNaN(num) || num <= 0) {
      setError('Enter a positive number of items')
      return
    }
    setLoading(true)
    try {
      const packs = await calculatePacks(num)
      setResult(packs)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Calculation failed')
    } finally {
      setLoading(false)
    }
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key === 'Enter') handleCalculate()
  }

  const sortedEntries = result
    ? Object.entries(result)
        .map(([size, qty]) => [parseInt(size), qty] as [number, number])
        .sort((a, b) => b[0] - a[0])
    : []

  const totalItems = sortedEntries.reduce(
    (sum, [size, qty]) => sum + size * qty,
    0
  )
  const totalPacks = sortedEntries.reduce((sum, [, qty]) => sum + qty, 0)

  return (
    <div className="card">
      <h2>Calculate packs for order</h2>
      <div className="calc-input">
        <label htmlFor="items">Items:</label>
        <input
          id="items"
          type="number"
          min="1"
          placeholder="e.g. 263"
          value={items}
          onChange={(e) => setItems(e.target.value)}
          onKeyDown={handleKeyDown}
        />
        <button
          className="btn-primary"
          onClick={handleCalculate}
          disabled={loading}
        >
          {loading ? 'Calculating...' : 'Calculate'}
        </button>
      </div>
      {error && <p className="msg-error">{error}</p>}
      {result && (
        <div className="result">
          <table>
            <thead>
              <tr>
                <th>Pack</th>
                <th>Quantity</th>
              </tr>
            </thead>
            <tbody>
              {sortedEntries.map(([size, qty]) => (
                <tr key={size}>
                  <td>{size}</td>
                  <td>{qty}</td>
                </tr>
              ))}
            </tbody>
            <tfoot>
              <tr>
                <td>Total items: {totalItems}</td>
                <td>Total packs: {totalPacks}</td>
              </tr>
            </tfoot>
          </table>
        </div>
      )}
    </div>
  )
}
