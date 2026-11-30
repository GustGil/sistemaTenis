export const STAGE_TARGET_LABELS = {
  pending: 'Etapa 1 · Captura & Scraping (Pending)',
  'generated queries': 'Etapa 2 · Queries Geradas (Pronto p/ Coleta)',
  data_extracted: 'Etapa 4 · Dados Extraídos (Pronto p/ Validação)',
  'data fully collected': 'Etapa 5 · Validado & Pontuado (Pronto p/ Vetor)',
}

const STAGE_TARGET_LABELS_EN = {
  pending: 'Stage 1 · Discovery & Scraping (Pending)',
  'generated queries': 'Stage 2 · Queries Ready (Ready to Collect)',
  data_extracted: 'Stage 4 · Specs Extracted (Ready to Validate)',
  'data fully collected': 'Stage 5 · Validated & Scored (Ready to Vectorize)',
}

export function getStageTargetLabels(lang = 'pt') {
  return lang === 'en' ? STAGE_TARGET_LABELS_EN : STAGE_TARGET_LABELS
}

/**
 * Calcula o percentual concluído DENTRO da etapa atual (0–100%)
 * e o quanto falta (100 - stagePct) para avançar para a próxima tabela/etapa.
 */
export function computeStageProgress(item, stageNumber, lang = 'pt') {
  const isEn = lang === 'en'
  if (item.status === 'vectorized') {
    return {
      stagePct: 100,
      remainingPct: 0,
      globalPct: 100,
      nextLabel: isEn ? '100% Cycle Complete' : 'Ciclo 100% Concluído',
      substepText:
        item.step_message ||
        (isEn ? 'Indexed in 768D vector engine' : 'Indexado no motor vetorial 768D'),
    }
  }

  const rawGlobal = typeof item.progress === 'number' ? item.progress : 0
  const isFailed = item.status?.endsWith('_failed')

  switch (stageNumber) {
    case 1: {
      const stagePct =
        rawGlobal > 10 ? Math.min(95, Math.round(((rawGlobal - 10) / 15) * 100)) : 20
      return {
        stagePct,
        remainingPct: Math.max(0, 100 - stagePct),
        globalPct: Math.max(10, rawGlobal),
        nextLabel: isEn ? 'Stage 2 (AI Queries)' : 'Etapa 2 (Queries IA)',
        substepText:
          item.step_message ||
          (isEn
            ? 'Captured in Stage 1 · awaiting query generation'
            : 'Capturado pelo Scraper · aguardando geração de queries'),
      }
    }
    case 2: {
      const stagePct =
        rawGlobal > 25 ? Math.min(95, Math.round(((rawGlobal - 25) / 15) * 100)) : 35
      return {
        stagePct,
        remainingPct: Math.max(0, 100 - stagePct),
        globalPct: Math.max(25, rawGlobal),
        nextLabel: isEn ? 'Stage 3 (Web Collection)' : 'Etapa 3 (Coleta Web)',
        substepText:
          item.step_message ||
          (isEn
            ? 'Queries ready · awaiting Collector worker'
            : 'Queries prontas · aguardando worker do Collector'),
      }
    }
    case 3: {
      let stagePct = 25
      if (rawGlobal >= 54) stagePct = 90
      else if (rawGlobal >= 48) stagePct = 72
      else if (rawGlobal >= 40) stagePct = 50
      else if (rawGlobal >= 30) stagePct = 28
      if (isFailed) stagePct = 45
      return {
        stagePct,
        remainingPct: Math.max(0, 100 - stagePct),
        globalPct: Math.max(40, rawGlobal),
        nextLabel: isEn ? 'Stage 4 (Validation)' : 'Etapa 4 (Validação)',
        substepText:
          item.step_message ||
          (isFailed
            ? isEn
              ? 'Retry limit reached during web extraction'
              : 'Limite de tentativas atingido na extração web'
            : isEn
              ? 'Searching technical sources and extracting specs'
              : 'Buscando fontes técnicas e extraindo especificações'),
      }
    }
    case 4: {
      let stagePct = 20
      if (item.status === 'data_extracted') stagePct = 25
      if (rawGlobal >= 78) stagePct = 88
      else if (rawGlobal >= 72) stagePct = 68
      else if (rawGlobal >= 65) stagePct = 45
      if (isFailed) stagePct = 55
      return {
        stagePct,
        remainingPct: Math.max(0, 100 - stagePct),
        globalPct: Math.max(60, rawGlobal),
        nextLabel: isEn ? 'Stage 5 (Vectorization)' : 'Etapa 5 (Vetorização)',
        substepText:
          item.step_message ||
          (item.status === 'data_extracted'
            ? isEn
              ? 'Technical data extracted · awaiting audit & 0–100 ratings'
              : 'Dados técnicos extraídos · aguardando auditoria e ratings 0–100'
            : isFailed
              ? isEn
                ? 'Failed semantic/structural validation'
                : 'Reprovado na validação semântica/estrutural'
              : isEn
                ? 'Auditing semantic cohesion and computing 0–100 ratings'
                : 'Auditando coesão semântica e calculando ratings 0–100'),
      }
    }
    case 5:
    default: {
      let stagePct = 30
      if (item.status === 'data fully collected') stagePct = 35
      if (rawGlobal >= 95) stagePct = 92
      else if (rawGlobal >= 88) stagePct = 70
      if (isFailed) stagePct = 60
      return {
        stagePct,
        remainingPct: Math.max(0, 100 - stagePct),
        globalPct: Math.max(82, rawGlobal),
        nextLabel: isEn ? '100% Collected' : '100% Coletado',
        substepText:
          item.step_message ||
          (item.status === 'data fully collected'
            ? isEn
              ? '0–100 ratings validated · awaiting 768D vector embedding'
              : 'Ratings 0–100 validados · aguardando embedding vetorial 768D'
            : isFailed
              ? isEn
                ? 'Failed to generate 768D vector embedding'
                : 'Falha ao gerar embedding vetorial 768D'
              : isEn
                ? 'Generating 768D semantic vector on Gemini Embeddings'
                : 'Gerando vetor semântico 768D no Gemini Embeddings'),
      }
    }
  }
}
