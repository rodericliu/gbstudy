import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import type { DailyClickStat } from '../api/types'

interface StatsChartProps {
  data: DailyClickStat[]
  title?: string
}

export function StatsChart({ data, title = '最近 30 天点击（Asia/Shanghai）' }: StatsChartProps) {
  const chartData = data.map((row) => ({
    ...row,
    label: row.date.slice(5),
  }))

  return (
    <div className="card chart-card">
      <h3>{title}</h3>
      <div className="chart-wrap">
        <ResponsiveContainer width="100%" height={260}>
          <BarChart data={chartData} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
            <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
            <XAxis
              dataKey="label"
              tick={{ fontSize: 11 }}
              interval="preserveStartEnd"
              minTickGap={12}
            />
            <YAxis allowDecimals={false} tick={{ fontSize: 11 }} width={36} />
            <Tooltip
              formatter={(value) => [`${value ?? 0} 次`, '点击']}
              labelFormatter={(_, payload) => {
                const row = payload?.[0]?.payload as { date?: string } | undefined
                return row?.date ?? ''
              }}
            />
            <Bar dataKey="clicks" fill="var(--primary)" radius={[4, 4, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </div>
    </div>
  )
}