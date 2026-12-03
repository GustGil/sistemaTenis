import { useState } from 'react'
import { resolveSneakerFallbackImage, resolveSneakerImage } from '../utils/format'

export function SneakerImage({
  sneaker,
  alt,
  className = 'h-full w-full object-cover',
  loading = 'lazy',
}) {
  const primarySrc = resolveSneakerImage(sneaker)
  const fallbackSrc = resolveSneakerFallbackImage(sneaker)
  const [failedSrc, setFailedSrc] = useState('')

  const src = failedSrc === primarySrc ? fallbackSrc : primarySrc

  return (
    <img
      src={src}
      alt={alt || sneaker?.name || 'Tênis esportivo'}
      loading={loading}
      decoding="async"
      onError={() => {
        if (src !== fallbackSrc) {
          setFailedSrc(primarySrc)
        }
      }}
      className={className}
    />
  )
}
