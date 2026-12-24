export default {
  dubias: {
    actions: { fingerprint: 'Fingerprint detection', verify: 'Verify fingerprint', start: 'Start detection', stop: 'Stop', manualVerify: 'Verify manually', export: 'Export JSON report' },
    title: 'Dubias model fingerprint detection', target: 'Target', custom: 'Custom API test', refresh: 'Refresh',
    bank: 'Reference bank', bankInfo: 'Built {builtAt} · {count} models', model: 'Model', endpoint: 'API URL', apiKey: 'API key', getModels: 'Get models', showKey: 'Show API key', hideKey: 'Hide API key',
    effort: 'Reasoning effort', effortHint: 'Leave blank or enter a reasoning_effort value supported by the upstream.', format: 'API protocol',
    formats: { openai: 'Chat Completions', responses: 'Responses', anthropic: 'Messages', gemini: 'Gemini API' },
    serviceTier: 'Service tier', serviceTiers: { flex: 'Flex', default: 'Default', fast: 'Fast', ultrafast: 'Ultrafast' }, noServiceTier: 'Do not send a service tier parameter.',
    options: {
      stream: 'Streaming output', streamHint: 'Display while generating', parallel: 'Parallel requests', parallelHint: 'Send three samples at once',
      relaxed: 'Relaxed mode', relaxedHint: 'Stop streaming when the target count is reached; trim extra numbers from complete non-streaming replies. Disabled requires natural completion.',
      autoVerify: 'Verify automatically after sampling', tokenizerProbe: 'Tokenizer probe',
      tokenizerHint: 'Send a control request and short texts to identify the upstream tokenizer. Usually about 12 requests, at most 22. Results are advisory and do not affect ranking or delay detection.',
      imageMode: 'Image mode', imageHint: 'Render prompts as images. The request text is generic and contains no challenge keywords. Image support is required; tokenizer probes remain textual.',
      shareStats: 'Help improve model fingerprint statistics', shareHint: 'Upload a hashed API hostname, tested model, and result to improve the open algorithm and reference bank. No plaintext URL, key, or response is included.', shareDisabled: 'Only public-domain requests relayed by this site are counted. Disabled automatically.',
    },
    connection: 'Connection', connections: { auto: 'Automatic', direct: 'Direct', proxy: 'Site proxy', worker: 'Self-hosted Worker (recommended)' }, directHint: 'Requests are sent from the browser and may be limited by CSP/CORS.', workerUrl: 'Worker URL', checkWorker: 'Check proxy',
    samples: 'Samples', empty: 'Empty', requesting: 'Requesting', sampling: 'Sampling', complete: 'Complete', capped: 'Capped', error: 'Error', stopped: 'Stopped', sampled: '{count} / {target} sampled', ttft: 'TTFT', throughput: 'Throughput', resample: 'Resample', clear: 'Clear', details: 'Details',
    result: 'Verification result', outcomes: { match: 'Match', mismatch: 'Mismatch', low: 'Low confidence', not_model: 'Not model sequence', unscorable: 'Unscorable', error: 'Error' }, prediction: 'Top-1 prediction', confidence: 'Calibrated confidence', candidates: 'Candidates', sequence: 'Sequence autocorrelation',
    tokenizer: 'Tokenizer probe', tokenizerProgress: '{count} requests probed', tokenizerExact: 'Exact match', tokenizerRelated: 'Related variant', tokenizerUnknown: 'Tokenizer not catalogued', consistency: 'Claim consistency', consistent: 'Consistent', inconsistent: 'Inconsistent', uncertain: 'Pending', baselineDrift: 'Baseline drift detected',
    usageNotice: 'Usage notice: closed-set reference ranking is not authentication; never use it as the sole basis for an accusation; this is an MIT open-source research project.',
    alert: 'Fingerprint alert', filterAlert: 'Filter alerts', review: 'Review now', ignore: 'Ignore alert', monitorFingerprint: 'Fingerprint', monitorConfig: 'Scheduled model fingerprint checks and alerts (Dubias)', enableScheduled: 'Enable scheduled fingerprint checks and alerts', interval: 'Check interval', intervals: { h6: 'Every 6 hours', h12: 'Every 12 hours', h24: 'Every 24 hours', h72: 'Every 72 hours' }, monitorOptions: 'Inspection options', match: 'Matched', mismatch: 'Suspected replacement', low: 'Low confidence', unchecked: 'Unchecked',
  },
}
