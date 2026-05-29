import type { VerdictResponse } from '../types'

interface Props {
  result: VerdictResponse
}

const verdictColor: Record<string, string> = {
  'SHIP IT!': 'text-green-400',
  'Fuck it, ship it!': 'text-yellow-400',
  'Maybe not...': 'text-orange-400',
  'CRITICAL FAILURE - ABSOLUTELY NOT': 'text-red-500',
}

export default function VerdictResult({ result }: Props) {
  const color = verdictColor[result.verdict] ?? 'text-gray-300'

  return (
    <div className="bg-gray-900 rounded-xl p-8 w-full max-w-2xl">
      <h2 className={`text-5xl font-black tracking-wide mb-4 ${color}`}>
        {result.verdict}
      </h2>

      <p className="text-xl text-gray-400 mb-6">Score: {result.score}</p>

      <ul className="list-none p-0 space-y-2">
        {result.factors.map((factor) => {
          const scoreColor = factor.score > 0
            ? 'text-green-400'
            : factor.score < 0
            ? 'text-red-400'
            : 'text-gray-400'

          return (
            <li key={factor.name} className="bg-gray-800 rounded p-4 flex justify-between items-start gap-4">
              <div>
                <span className="font-semibold text-white">{factor.name}</span>
                <span className="text-gray-400 ml-2 text-sm">{factor.reason}</span>
              </div>
              <span className={`font-bold shrink-0 ${scoreColor}`}>
                {factor.score > 0 ? `+${factor.score}` : factor.score}
              </span>
            </li>
          )
        })}
      </ul>
    </div>
  )
}
