# web/src/components/ui/chart.tsx

- TooltipNameType · type · L13-L13 — type TooltipNameType = number | string
- ChartConfig · type · L15-L24 — type ChartConfig = Record< string, { label?: React.ReactNode icon?: React.ComponentType } & ( | { color?: string; theme?: never } | { color?: never; theme: Record<keyof typeof THEMES, string> } ) >
- ChartContextProps · type · L26-L28 — type ChartContextProps = { config: ChartConfig }
- useChart · function · L32-L40 — function useChart()
- ChartContainer · function · L42-L82 — function ChartContainer({ id, className, children, config, initialDimension = INITIAL_DIMENSION, ...props }: React.ComponentProps<"div"> & { config: ChartConfig children: React.ComponentProps< typeof RechartsPrimitive.ResponsiveContainer >["children"] initialDimension?: { width: number height: number } })
- ChartStyle · function · L84-L115 — ChartStyle = ({ id, config }: { id: string; config: ChartConfig })
- ChartTooltipContent · function · L119-L271 — function ChartTooltipContent({ active, payload, className, indicator = "dot", hideLabel = false, hideIndicator = false, label, labelFormatter, labelClassName, formatter, color, nameKey, labelKey, }: React.ComponentProps<typeof RechartsPrimitive.Tooltip> & React.ComponentProps<"div"> & { hideLabel?: boolean hideIndicator?: boolean indicator?: "line" | "dot" | "dashed" nameKey?: string labelKey?: string } & Omit< RechartsPrimitive.DefaultTooltipContentProps< TooltipValueType, TooltipNameType >, "accessibilityLayer" >)
- ChartLegendContent · function · L275-L328 — function ChartLegendContent({ className, hideIcon = false, payload, verticalAlign = "bottom", nameKey, }: React.ComponentProps<"div"> & { hideIcon?: boolean nameKey?: string } & RechartsPrimitive.DefaultLegendContentProps)
- getPayloadConfigFromPayload · function · L330-L364 — function getPayloadConfigFromPayload( config: ChartConfig, payload: unknown, key: string )
