import { useState } from 'react'
import type { VerdictResponse } from './types'
import { fetchVerdict } from './api'
import VerdictResult from './components/VerdictResult'

export default function App() {
  const [days, setDays] = useState(0);
  const [result, setResult] = useState<VerdictResponse | null>(null);
  const [loading, setLoading] = useState(false);

  const handleSubmit = async () => {
    setLoading(true);
    try {
      const verdictResult = await fetchVerdict(days);
      setResult(verdictResult);
    } catch (error) {
      console.error('Error fetching verdict:', error);
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="min-h-screen bg-gray-950 text-white flex flex-col items-center justify-start p-8">
      <h1 className="text-4xl font-bold mb-8">🎰 Deploy Roulette</h1>

      <div className="flex items-center gap-4 mb-8">
        <label htmlFor="days" className="text-gray-300">Days since last incident:</label>
        <input
          type="number"
          id="days"
          value={days}
          onChange={(e) => setDays(Number(e.target.value))}
          min={0}
          className="bg-gray-800 border border-gray-600 rounded px-3 py-2 w-32 text-white"
        />
        <button
          onClick={handleSubmit}
          disabled={loading}
          className="bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 disabled:cursor-not-allowed rounded px-6 py-2 font-semibold transition-colors"
        >
          {loading ? 'Connecting with the universe...' : 'Consult the higher beings'}
        </button>
      </div>

      {result && <VerdictResult result={result} />}
    </main>
  )
}
