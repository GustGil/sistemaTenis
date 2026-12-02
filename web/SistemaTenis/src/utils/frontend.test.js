import assert from 'node:assert/strict'
import test from 'node:test'
import {
  computeAverageRating,
  formatMillimeters,
  formatPrice,
  getRatingMetrics,
  hasComparableMetrics,
  resolveSneakerImage,
} from './format.js'
import { normalizeLang, translate } from '../i18n/translations.js'
import { STAGE_TARGET_LABELS, computeStageProgress, getStageTargetLabels } from './pipeline.js'

test('formatPrice formata price_cents em BRL ou usa fallback textual', () => {
  const formatted = formatPrice({ price_cents: 89990, price: 'R$ 899,90' })
  assert.match(formatted, /899,90/)
  assert.equal(formatPrice({ price: 'R$ 1.199,00' }), 'R$ 1.199,00')
  assert.equal(formatPrice({}), 'Sob consulta')
})

test('computeAverageRating e hasComparableMetrics validam ratings inteiros 0-100', () => {
  const shoe = {
    ratings: { cushioning: 90, grip: 80, comfort: 85, weight: 75, durability: 90 },
  }
  assert.equal(hasComparableMetrics(shoe), true)
  assert.equal(computeAverageRating(shoe.ratings), 84)
  assert.equal(hasComparableMetrics({ ratings: {} }), false)
  assert.equal(computeAverageRating(null), null)
})

test('formatMillimeters e resolveSneakerImage tratam entradas ausentes e URLs https', () => {
  assert.equal(formatMillimeters(37.5), '37.5 mm')
  assert.equal(formatMillimeters(0), '—')
  assert.equal(
    resolveSneakerImage({ image_url: 'https://cdn.nike.com/pegasus.jpg' }),
    'https://cdn.nike.com/pegasus.jpg'
  )
  const fallback = resolveSneakerImage({ id: 'abc123', name: 'Nike Test' })
  assert.ok(fallback.length > 0)
})

test('computeStageProgress calcula porcentagem da etapa atual e quanto falta para a próxima', () => {
  const s1 = computeStageProgress({ status: 'pending', progress: 10 }, 1)
  assert.equal(s1.stagePct + s1.remainingPct, 100)
  assert.match(s1.nextLabel, /Etapa 2/)

  const s3 = computeStageProgress({ status: 'collecting', progress: 50 }, 3)
  assert.equal(s3.stagePct, 72)
  assert.equal(s3.remainingPct, 28)
  assert.match(s3.nextLabel, /Etapa 4/)

  const done = computeStageProgress({ status: 'vectorized', progress: 100 }, 6)
  assert.equal(done.stagePct, 100)
  assert.equal(done.remainingPct, 0)
  assert.ok(Object.keys(STAGE_TARGET_LABELS).includes('data_extracted'))
})

test('i18n normalizeLang, translate e helpers localizam PT/EN com interpolação', () => {
  assert.equal(normalizeLang('pt-BR'), 'pt')
  assert.equal(normalizeLang('en-US'), 'en')
  assert.equal(normalizeLang('es'), 'pt')

  assert.equal(translate('pt', 'nav.login'), 'Entrar')
  assert.equal(translate('en', 'nav.login'), 'Sign in')
  assert.equal(translate('en', 'compareBar.arena', { count: 3 }), 'ARENA 3/4')

  assert.equal(formatPrice({}, 'en'), 'Price on request')
  const enMetrics = getRatingMetrics('en')
  assert.equal(enMetrics[0].label, 'Cushioning')

  const enStage = computeStageProgress({ status: 'pending', progress: 10 }, 1, 'en')
  assert.match(enStage.nextLabel, /Stage 2/)
  assert.match(getStageTargetLabels('en').pending, /Stage 1/)

  assert.equal(translate('pt', 'chat.skipQualification'), 'Recomendar direto')
  assert.equal(translate('en', 'chat.skipQualification'), 'Recommend directly')
  assert.equal(translate('pt', 'chat.adherence', { pct: 91 }), 'Aderência: 91%')
  assert.equal(translate('en', 'chat.adherence', { pct: 91 }), 'Match: 91%')
  assert.equal(translate('pt', 'modalities.road_running'), 'Corrida de Rua')
  assert.equal(translate('en', 'modalities.road_running'), 'Road Running')
  assert.equal(translate('pt', 'adminGov.humanVerification'), 'Verificação Humana')
  assert.equal(translate('en', 'adminGov.humanVerification'), 'Human Verification')
})
