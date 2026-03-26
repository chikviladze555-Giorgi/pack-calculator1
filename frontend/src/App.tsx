import { useState } from 'react'
import PackSizes from './components/PackSizes'
import Calculator from './components/Calculator'
import './App.css'

export default function App() {
  const [refreshKey, setRefreshKey] = useState(0)

  return (
    <div className="app">
      <h1>Order Packs Calculator</h1>
      <PackSizes onSizesChange={() => setRefreshKey((k) => k + 1)} />
      <Calculator refreshKey={refreshKey} />
    </div>
  )
}
