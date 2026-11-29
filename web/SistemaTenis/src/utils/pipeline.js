export const STAGE_TARGET_LABELS = {
  pending: 'Etapa 1 · Captura & Scraping (Pending)',
  'generated queries': 'Etapa 2 · Queries Geradas (Pronto p/ Coleta)',
  data_extracted: 'Etapa 4 · Dados Extraídos (Pronto p/ Validação)',
  'data fully collected': 'Etapa 5 · Validado & Pontuado (Pronto p/ Vetor)',
}

/**
 * Calcula o percentual concluído DENTRO da etapa atual (0–100%)
 * e o quanto falta (100 - stagePct) para avançar para a próxima tabela/etapa.
 */
export function computeStageProgress(item, stageNumber) {
  if (item.status === 'vectorized') {
    return {
      stagePct: 100,
      remainingPct: 0,
      globalPct: 100,
      nextLabel: 'Ciclo 100% Concluído',
      substepText: item.step_message || 'Indexado no motor vetorial 768D',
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
        nextLabel: 'Etapa 2 (Queries IA)',
        substepText: item.step_message || 'Capturado pelo Scraper · aguardando geração de queries',
      }
    }
    case 2: {
      const stagePct =
        rawGlobal > 25 ? Math.min(95, Math.round(((rawGlobal - 25) / 15) * 100)) : 35
      return {
        stagePct,
        remainingPct: Math.max(0, 100 - stagePct),
        globalPct: Math.max(25, rawGlobal),
        nextLabel: 'Etapa 3 (Coleta Web)',
        substepText: item.step_message || 'Queries prontas · aguardando worker do Collector',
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
        nextLabel: 'Etapa 4 (Validação)',
        substepText:
          item.step_message ||
          (isFailed
            ? 'Limite de tentativas atingido na extração web'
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
        nextLabel: 'Etapa 5 (Vetorização)',
        substepText:
          item.step_message ||
          (item.status === 'data_extracted'
            ? 'Dados técnicos extraídos · aguardando auditoria e ratings 0–100'
            : isFailed
              ? 'Reprovado na validação semântica/estrutural'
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
        nextLabel: '100% Coletado',
        substepText:
          item.step_message ||
          (item.status === 'data fully collected'
            ? 'Ratings 0–100 validados · aguardando embedding vetorial 768D'
            : isFailed
              ? 'Falha ao gerar embedding vetorial 768D'
              : 'Gerando vetor semântico 768D no Gemini Embeddings'),
      }
    }
  }
}
