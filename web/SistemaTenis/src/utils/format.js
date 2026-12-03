const heroEditorialImg = new URL('../assets/hero-editorial.jpg', import.meta.url).href
const craftSoleImg = new URL('../assets/craft-sole.jpg', import.meta.url).href
const athleteStrideImg = new URL('../assets/athlete-stride.jpg', import.meta.url).href

export const RADAR_PALETTE = ['#C8FF00', '#38BDF8', '#FB923C', '#F43F5E']

import { translate } from '../i18n/translations.js'

export const RATING_METRICS = [
  { key: 'cushioning', label: 'Amortecimento', short: 'Amort.' },
  { key: 'grip', label: 'Aderência', short: 'Ader.' },
  { key: 'comfort', label: 'Conforto', short: 'Conf.' },
  { key: 'weight', label: 'Leveza', short: 'Leveza' },
  { key: 'durability', label: 'Durabilidade', short: 'Durab.' },
]

export function getRatingMetrics(lang = 'pt') {
  return [
    { key: 'cushioning', label: translate(lang, 'metrics.cushioning'), short: translate(lang, 'metrics.cushioningShort') },
    { key: 'grip', label: translate(lang, 'metrics.grip'), short: translate(lang, 'metrics.gripShort') },
    { key: 'comfort', label: translate(lang, 'metrics.comfort'), short: translate(lang, 'metrics.comfortShort') },
    { key: 'weight', label: translate(lang, 'metrics.weight'), short: translate(lang, 'metrics.weightShort') },
    { key: 'durability', label: translate(lang, 'metrics.durability'), short: translate(lang, 'metrics.durabilityShort') },
  ]
}

export function formatPrice(sneaker, lang = 'pt') {
  if (!sneaker) return '—'
  if (typeof sneaker.price_cents === 'number' && sneaker.price_cents > 0) {
    return (sneaker.price_cents / 100).toLocaleString('pt-BR', {
      style: 'currency',
      currency: 'BRL',
    })
  }
  return sneaker.price || translate(lang, 'card.onRequest')
}

export function computeAverageRating(ratings) {
  if (!ratings) return null
  const values = RATING_METRICS.map((m) => Number(ratings[m.key])).filter(
    (n) => Number.isFinite(n) && n > 0,
  )
  if (values.length === 0) return null
  return Math.round(values.reduce((acc, v) => acc + v, 0) / values.length)
}

export function formatMillimeters(value) {
  if (typeof value !== 'number' || value <= 0) return '—'
  return `${value.toFixed(1)} mm`
}

export function hasComparableMetrics(sneaker) {
  const ratings = sneaker?.ratings
  if (!ratings) return false
  return RATING_METRICS.some((m) => {
    const val = ratings[m.key]
    return typeof val === 'number' && Number.isFinite(val) && val > 0
  })
}

const EDITORIAL_FALLBACK_IMAGES = [heroEditorialImg, craftSoleImg, athleteStrideImg]

export function resolveSneakerFallbackImage(sneaker) {
  const seedStr = String(sneaker?.id || sneaker?.name || 'trainki')
  let hash = 0
  for (let i = 0; i < seedStr.length; i += 1) {
    hash = (hash * 31 + seedStr.charCodeAt(i)) >>> 0
  }
  return EDITORIAL_FALLBACK_IMAGES[hash % EDITORIAL_FALLBACK_IMAGES.length]
}

export function resolveSneakerImage(sneaker) {
  const candidate = typeof sneaker?.image_url === 'string' ? sneaker.image_url.trim() : ''
  if (candidate.startsWith('https://') || candidate.startsWith('/')) {
    return candidate
  }
  return resolveSneakerFallbackImage(sneaker)
}
