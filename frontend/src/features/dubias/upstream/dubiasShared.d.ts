export type DubiasFormat = 'openai' | 'responses' | 'anthropic' | 'gemini'
export type DubiasServiceTier = 'flex' | 'default' | 'fast' | 'ultrafast'

export interface DubiasRequestConfig {
  baseUrl: string
  apiKey: string
  model: string
  format: DubiasFormat
  effort: string
  serviceTier?: DubiasServiceTier
  stream?: boolean
}

export interface DubiasPromptPayload {
  png: string
  text: string
}

export interface CompletionSnapshot {
  text: string
  responseModel?: string
  responseId?: string
  usage?: Record<string, unknown>
  providerReported?: string
  finishReason?: string
  capped: boolean
  completion: 'complete' | 'truncated' | 'unknown'
}

export interface ThroughputMeter {
  reasoning(): void
  update(value: string): void
  result(usage?: unknown): { ttftMs: number; tokensPerSecond?: number; estimated?: boolean } | undefined
}

export interface ListedModel {
  id: string
  name?: string
  ownedBy?: string
  efforts: string[]
  effortSource: 'api' | 'fallback' | 'none'
}

export interface TokenizerStep {
  probe: string | null
  state: 'requesting' | 'done' | 'failed'
  tokens?: number
  responseModel?: string
  error?: string
  errorCode?: string
  httpStatus?: number
}

export interface TokenizerObservation {
  probe: string | null
  tokens: number
  responseModel?: string
}

export interface TokenizerClassScore {
  id: string
  exact: number
  related: number
  matched: number
  compared: number
  overhead: number
}

export interface TokenizerLabScore {
  lab: string
  lab_name: string
  total: number
}

export interface TokenizerClaim {
  expected: string[]
  vendor: string
  firstParty: boolean
  probability: number
  status: 'consistent' | 'inconsistent' | 'uncertain'
}

export interface TokenizerVerdict {
  kind: 'exact' | 'related' | 'unknown'
  top: TokenizerClassScore
  confidence: number
  claim: TokenizerClaim | null
}

export interface TokenizerRun {
  steps: TokenizerStep[]
  observations: TokenizerObservation[]
  posterior: {
    classes: TokenizerClassScore[]
    alien: number
    answered: number
    unknown: number
    labs: TokenizerLabScore[]
  } | null
  verdict: TokenizerVerdict | null
  baselineDrift: boolean
  error?: { code?: string; message: string; httpStatus?: number }
}

export interface TokenizerReport {
  schema: 'fpd-tokenizer-v1'
  created_at: string
  model?: string
  bank: {
    generated_at: string
    classes: number
    probes: number
    archive_manifest_sha256: string
  }
  cancelled: boolean
  error?: { code?: string; message: string; http_status?: number }
  baseline_drift: boolean
  steps: TokenizerStep[]
  observations: TokenizerObservation[]
  verdict: TokenizerVerdict | null
  unknown?: number
  labs?: TokenizerLabScore[]
  classes?: TokenizerClassScore[]
}

export const TOKENIZER_MODEL: {
  maximumProbes: number
  minimumProbes: number
  stopAt: number
}

export function parseNumbers(text: string): number[]
export function requestedNumbers(numbers: number[], expectedCount: number): number[]
export function completionHeaders(
  config: DubiasRequestConfig,
  apiKey: string,
  stream: boolean
): Record<string, string>
export function completionBody(
  config: DubiasRequestConfig,
  prompt: string | DubiasPromptPayload,
  system?: string
): Record<string, unknown>
export function geminiEndpoint(url: URL, model: string, stream?: boolean): string
export function requestEndpoint(config: DubiasRequestConfig): string
export function isLocalApiUrl(url: URL): boolean
export function throughputMeter(startedAt?: number): ThroughputMeter
export function readCompletion(
  response: Response,
  format: DubiasFormat,
  onText?: (text: string) => void,
  onProgress?: (snapshot: CompletionSnapshot) => void,
  maxNumbers?: number,
  meter?: ThroughputMeter
): Promise<CompletionSnapshot>

export type DubiasTransport = (
  url: string,
  config: DubiasRequestConfig,
  body: Record<string, unknown>,
  signal?: AbortSignal
) => Promise<Response>

export function assertTokenizerBank(bank: unknown): void
export function probeTokenizer(
  config: DubiasRequestConfig,
  bank: unknown,
  options: {
    url: string
    transport: DubiasTransport
    signal?: AbortSignal
    concurrency?: number
    maximumProbes?: number
    timeoutMs?: number
    onUpdate?: (run: TokenizerRun) => void
  }
): Promise<TokenizerRun>
export function tokenizerReport(
  run: TokenizerRun,
  bank: unknown,
  meta: { createdAt: number; model: string }
): TokenizerReport

export function modelsEndpoint(baseUrl: string): string
export function fetchModelList(
  config: DubiasRequestConfig,
  transport?: (
    url: string,
    config: DubiasRequestConfig,
    signal?: AbortSignal,
    page?: { afterId: string; param?: string }
  ) => Promise<Response>,
  signal?: AbortSignal
): Promise<ListedModel[]>
export function parseModelList(
  payload: unknown,
  format?: DubiasFormat
): { models: ListedModel[]; next?: { afterId: string; param?: string } }
export function resolveReasoningEfforts(
  id: string,
  raw?: unknown,
  format?: DubiasFormat
): { efforts: string[]; source: 'api' | 'fallback' | 'none' }
