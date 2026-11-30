const API_BASE = '/api/v1'
const TRANSIENT_GATEWAY_STATUSES = new Set([502, 503, 504])

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

async function requestEnvelope(path, options = {}) {
  const method = (options.method || 'GET').toUpperCase()
  const hasIdempotencyKey = Boolean(
    options.headers &&
      (options.headers['Idempotency-Key'] || options.headers['idempotency-key']),
  )
  const maxAttempts = method === 'GET' || hasIdempotencyKey ? 3 : 1

  for (let attempt = 1; attempt <= maxAttempts; attempt++) {
    const response = await fetch(`${API_BASE}${path}`, {
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...(options.headers || {}),
      },
      ...options,
    })

    if (TRANSIENT_GATEWAY_STATUSES.has(response.status) && attempt < maxAttempts) {
      await sleep(2000 * attempt)
      continue
    }

    const payload = await response.json().catch(() => ({}))
    if (!response.ok) {
      const message =
        payload?.error?.message ||
        (TRANSIENT_GATEWAY_STATUSES.has(response.status)
          ? `Servidor inicializando no Render (HTTP ${response.status}). Aguarde alguns segundos e tente novamente.`
          : `Erro HTTP ${response.status}`)
      const err = new Error(message)
      err.status = response.status
      err.code = payload?.error?.code
      throw err
    }
    return payload
  }
}

async function request(path, options = {}) {
  const payload = await requestEnvelope(path, options)
  return payload.data
}

export function getCurrentUser() {
  return request('/auth/me', { method: 'GET' })
}

export function login(email, password) {
  return request('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })
}

export function register(name, email, password) {
  return request('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ name, email, password }),
  })
}

export function logout() {
  return request('/auth/logout', { method: 'POST' })
}

export async function listSneakers(filters = {}) {
  const params = new URLSearchParams()
  const entries = {
    category: filters.category,
    brand: filters.brand,
    min_price_cents: filters.min_price_cents,
    max_price_cents: filters.max_price_cents,
    min_cushioning: filters.min_cushioning,
    min_grip: filters.min_grip,
    min_comfort: filters.min_comfort,
    min_weight: filters.min_weight,
    min_durability: filters.min_durability,
    page: filters.page,
    limit: filters.limit,
  }
  for (const [key, val] of Object.entries(entries)) {
    if (val !== undefined && val !== null && val !== '') {
      params.set(key, String(val))
    }
  }
  const qs = params.toString()
  const payload = await requestEnvelope(`/sneakers${qs ? `?${qs}` : ''}`, { method: 'GET' })
  return {
    items: Array.isArray(payload.data) ? payload.data : [],
    meta: payload.meta || { page: 1, limit: 20, total: 0 },
  }
}

export function getSneakerById(id) {
  return request(`/sneakers/${encodeURIComponent(id)}`, { method: 'GET' })
}

export function compareSneakers(ids = []) {
  const clean = ids.map((id) => String(id).trim()).filter(Boolean)
  const qs = new URLSearchParams({ ids: clean.join(',') }).toString()
  return request(`/sneakers/compare?${qs}`, { method: 'GET' })
}

export function askChatRecommendations(body, { idempotencyKey } = {}) {
  const headers = idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : undefined
  return request('/chat/recommendations', {
    method: 'POST',
    headers,
    body: JSON.stringify(body),
  })
}

export function getPipelineStatus() {
  return request('/pipeline/status', { method: 'GET' })
}

export function getPipelineSneakers() {
  return request('/pipeline/sneakers', { method: 'GET' })
}

export function startPipeline(sneakerIds = []) {
  const cleanIds = Array.isArray(sneakerIds)
    ? sneakerIds.map((id) => String(id).trim()).filter(Boolean)
    : []
  return request('/pipeline/start', {
    method: 'POST',
    body: JSON.stringify(cleanIds.length > 0 ? { sneaker_ids: cleanIds } : {}),
  })
}

export function stopPipeline() {
  return request('/pipeline/stop', { method: 'POST' })
}

export function discoverSneakers(limit = 5, topic = '') {
  return request('/pipeline/discover', {
    method: 'POST',
    body: JSON.stringify({
      limit: Number(limit) || 5,
      topic: String(topic || '').trim(),
    }),
  })
}

export function pauseSneaker(id, reason = 'Pausado manualmente pelo operador') {
  return request(`/pipeline/sneakers/${encodeURIComponent(id)}/pause`, {
    method: 'POST',
    body: JSON.stringify({ reason }),
  })
}

export function resumeSneaker(id) {
  return request(`/pipeline/sneakers/${encodeURIComponent(id)}/resume`, {
    method: 'POST',
  })
}

export function rollbackSneaker(id, targetStatus, reason = 'Rollback manual pelo operador') {
  return request(`/pipeline/sneakers/${encodeURIComponent(id)}/rollback`, {
    method: 'POST',
    body: JSON.stringify({ target_status: targetStatus, reason }),
  })
}

export function subscribePipelineEvents({ onStatus, onPipeline, onOpen, onError }) {
  const source = new EventSource(`${API_BASE}/pipeline/events`, {
    withCredentials: true,
  })

  source.onopen = () => {
    onOpen?.()
  }

  source.addEventListener('status', (event) => {
    try {
      onStatus?.(JSON.parse(event.data))
    } catch {
      // ignora payload malformado
    }
  })

  source.addEventListener('pipeline', (event) => {
    try {
      onPipeline?.(JSON.parse(event.data))
    } catch {
      // ignora payload malformado
    }
  })

  source.onerror = (err) => {
    onError?.(err)
  }

  return () => source.close()
}
