import { useEffect, useState } from 'react'
import QRCode from 'qrcode'
import { Skeleton } from '@/components/ui/skeleton'

export function QrCodeSvg({ value, size = 176 }: { value: string; size?: number }) {
  const [rendered, setRendered] = useState<{ value: string; svg: string } | null>(null)

  useEffect(() => {
    let cancelled = false
    if (!value) return
    QRCode.toString(value, {
      type: 'svg',
      width: size,
      margin: 1,
      color: {
        dark: '#0F172A',
        light: '#FFFFFF',
      },
    })
      .then((out) => {
        if (!cancelled) setRendered({ value, svg: out })
      })
      .catch(() => {
        if (!cancelled) setRendered(null)
      })
    return () => {
      cancelled = true
    }
  }, [value, size])

  if (!value || !rendered || rendered.value !== value) {
    return <Skeleton className="h-[176px] w-[176px] rounded-md" />
  }

  return (
    <div
      className="inline-flex items-center justify-center rounded-md border border-border bg-white p-2.5"
      aria-label={`QR code for ${value}`}
      dangerouslySetInnerHTML={{ __html: rendered.svg }}
    />
  )
}
