/* eslint-disable */
/**
 * Upstream shared browser algorithms from Ikaleio/dubias (MIT License)
 * Source: https://github.com/Ikaleio/dubias (shared/fingerprint-core, completion-request, api-url, throughput, completion, tokenizer-*, model-list)
 */
var coded = (message, code, extra) => Object.assign(new Error(message), { code }, extra);

// shared/fingerprint-core.js
var VALUE_MIN = 1;
var VALUE_MAX = 355;
var DIMENSION = VALUE_MAX - VALUE_MIN + 1;
var ALPHA = 0.5;
function parseNumbers(text) {
  const runs = [];
  let current = [];
  let previousEnd = 0;
  for (const match of String(text).matchAll(/\d+/g)) {
    const separator = String(text).slice(previousEnd, match.index);
    const value = Number(match[0]);
    if (current.length && /\p{L}/u.test(separator)) {
      runs.push(current);
      current = [];
    }
    if (value >= VALUE_MIN && value <= VALUE_MAX)
      current.push(value);
    previousEnd = match.index + match[0].length;
  }
  if (current.length)
    runs.push(current);
  return runs.reduce((best, run) => run.length > best.length ? run : best, []);
}
function requestedNumbers(numbers, expectedCount) {
  return expectedCount > 0 ? numbers.slice(0, expectedCount) : numbers;
}

// shared/completion-request.ts
var COMPLETION_TIMEOUT_MS = 250000;
var SERVICE_TIERS = ["flex", "default", "fast", "ultrafast"];
var serviceTierField = (format) => format === "anthropic" ? "speed" : "service_tier";
var SPEED_BETA = "fast-mode-2026-02-01";
var sendsSpeed = (config) => config.format === "anthropic" && config.serviceTier !== undefined && config.serviceTier !== "default";
function isOpenCodeUrl(url) {
  try {
    return new URL(url).hostname === "opencode.ai";
  } catch {
    return false;
  }
}
var openCodeSessionId = () => `ses_${crypto.randomUUID()}`;
function completionHeaders(config, apiKey, stream) {
  const headers = { "Content-Type": "application/json", Accept: stream ? "text/event-stream" : "application/json" };
  if (config.format === "anthropic") {
    headers["x-api-key"] = apiKey;
    headers["anthropic-version"] = "2023-06-01";
    if (sendsSpeed(config))
      headers["anthropic-beta"] = SPEED_BETA;
  } else if (config.format === "gemini")
    headers["x-goog-api-key"] = apiKey;
  else
    headers.Authorization = `Bearer ${apiKey}`;
  return headers;
}
function userContent(format, prompt) {
  if (typeof prompt === "string")
    return prompt;
  const text = { type: format === "responses" ? "input_text" : "text", text: prompt.text };
  if (format === "anthropic")
    return [{ type: "image", source: { type: "base64", media_type: "image/png", data: prompt.png } }, text];
  const url = `data:image/png;base64,${prompt.png}`;
  return [format === "responses" ? { type: "input_image", image_url: url, detail: "auto" } : { type: "image_url", image_url: { url } }, text];
}
function completionBody(config, prompt, system = "") {
  if (config.format === "gemini") {
    const parts = typeof prompt === "string" ? [{ text: prompt }] : [{ inlineData: { mimeType: "image/png", data: prompt.png } }, { text: prompt.text }];
    const body = { contents: [{ role: "user", parts }] };
    if (system)
      body.systemInstruction = { parts: [{ text: system }] };
    const effort = config.effort.trim().toLowerCase();
    if (effort && effort !== "default") {
      const budget = effort === "none" ? 0 : /^(-1|\d+)$/.test(effort) ? Number(effort) : undefined;
      if (budget === undefined ? !["minimal", "low", "medium", "high", "xhigh"].includes(effort) : budget > 2147483647) {
        throw new Error("Use a Gemini thinking level (minimal, low, medium, high, xhigh) or a numeric thinking budget.");
      }
      body.generationConfig = { thinkingConfig: budget === undefined ? { thinkingLevel: effort.toUpperCase() } : { thinkingBudget: budget } };
    }
    if (config.serviceTier === "ultrafast")
      throw new Error("Gemini API service tiers are default, flex, and priority (fast).");
    if (config.serviceTier === "flex" || config.serviceTier === "fast") {
      body.service_tier = config.serviceTier === "fast" ? "priority" : "flex";
    }
    return body;
  }
  const messages = [{ role: "user", content: userContent(config.format, prompt) }];
  let body = { model: config.model, messages, max_tokens: 8192, stream: config.stream ?? true };
  if (config.format === "anthropic") {
    if (system)
      body.system = system;
    if (config.effort === "none")
      body.thinking = { type: "disabled" };
    else if (config.effort && config.effort !== "default") {
      body.thinking = { type: "adaptive" };
      body.output_config = { effort: config.effort };
    }
  } else if (config.format === "responses") {
    body = { model: config.model, input: messages, max_output_tokens: 8192, stream: config.stream ?? true, store: false };
    if (system)
      body.instructions = system;
    if (config.effort && config.effort !== "default")
      body.reasoning = { effort: config.effort };
  } else {
    if (system)
      messages.unshift({ role: "system", content: system });
    if (/^openpangu-/i.test(config.model) && config.effort === "none")
      body.chat_template_kwargs = { thinking: false };
    else if (config.effort && config.effort !== "default")
      body.reasoning_effort = config.effort;
  }
  if (config.serviceTier && config.serviceTier !== "default")
    body[serviceTierField(config.format)] = config.serviceTier;
  return body;
}

// shared/api-url.ts
var geminiMethod = /:(?:generateContent|streamGenerateContent)$/;
function geminiEndpoint(url, model, stream = true) {
  const id = model.replace(/^models\//, "");
  if (!/^[a-z0-9][a-z0-9_.-]*$/i.test(id))
    throw new Error("Use a Gemini model ID, optionally prefixed with models/.");
  const path = url.pathname.replace(/\/+$/, "");
  const full = /^(.*\/models\/)([^/]+):(generateContent|streamGenerateContent)$/.exec(path);
  if (url.search && !(full?.[3] === "streamGenerateContent" && url.search === "?alt=sse")) {
    throw new Error("Gemini streaming endpoints only accept the query ?alt=sse.");
  }
  if (full && full[2] !== id)
    throw new Error("The Gemini endpoint model does not match the configured model.");
  if (!full && (geminiMethod.test(path) || /\/(responses|messages|chat\/completions)$/.test(path))) {
    throw new Error("The endpoint does not match the Gemini API.");
  }
  const base = path || "/v1beta";
  const models = full?.[1] ?? (base.endsWith("/models") ? base + "/" : base + "/models/");
  url.pathname = models + id + (stream ? ":streamGenerateContent" : ":generateContent");
  url.search = stream ? "?alt=sse" : "";
  return url.href;
}
function isLocalApiUrl(url) {
  const hostname = url.hostname.replace(/\.$/, "");
  if (hostname.startsWith("[")) {
    const address = hostname.slice(1, -1);
    if (address.startsWith("::ffff:")) {
      const groups = address.slice(7).split(":");
      if (groups.length !== 2)
        return false;
      const high = Number.parseInt(groups[0], 16), low = Number.parseInt(groups[1], 16);
      return isLocalIpv4([high >> 8, high & 255, low >> 8, low & 255]);
    }
    return address === "::1" || /^(?:f[cd][0-9a-f]{2}|fe[89ab][0-9a-f]):/.test(address);
  }
  if (/^\d+\.\d+\.\d+\.\d+$/.test(hostname))
    return isLocalIpv4(hostname.split(".").map(Number));
  return !hostname.includes(".") || /(?:^|\.)(?:localhost|local|internal|lan|home\.arpa)$/.test(hostname);
}
function isLocalIpv4([a, b]) {
  return a === 127 || a === 10 || a === 172 && b >= 16 && b <= 31 || a === 192 && b === 168 || a === 169 && b === 254;
}

// shared/throughput.ts
var MIN_WINDOW_MS = 250;
var MIN_EVENTS = 4;
var MIN_TOKENS = 16;
var USAGE_RATIO = [0.5, 2];
var USAGE_GRACE_MS = 1500;
async function readBefore(reader, deadline) {
  if (deadline === Infinity)
    return reader.read();
  let clear = () => {};
  const expired = new Promise((resolve) => {
    const timer = setTimeout(resolve, Math.max(0, deadline - performance.now()));
    clear = () => clearTimeout(timer);
  });
  try {
    return await Promise.race([reader.read(), expired]);
  } finally {
    clear();
  }
}
function estimateTokens(text) {
  let tokens = 0;
  for (const [part] of text.matchAll(/ ?\p{L}+|\p{N}+|\s+|[^\s\p{L}\p{N}]+/gu)) {
    tokens += /\p{N}/u.test(part) ? Math.ceil(part.length / 3) : /\p{L}/u.test(part) ? Math.ceil(part.length / 4) : 1;
  }
  return tokens;
}
function outputUsage(value) {
  const usage = value && typeof value === "object" ? value : {};
  if (typeof usage.candidatesTokenCount === "number" && usage.candidatesTokenCount > 0)
    return { output: usage.candidatesTokenCount, reasoning: 0 };
  const output = usage.completion_tokens ?? usage.output_tokens;
  if (typeof output !== "number" || output <= 0)
    return;
  const reasoning = (usage.completion_tokens_details ?? usage.output_tokens_details)?.reasoning_tokens;
  return { output, reasoning: typeof reasoning === "number" ? reasoning : undefined };
}
function throughputMeter(startedAt = performance.now()) {
  let text = "", events = 0, reasoningAt, firstAt = 0, firstLength = 0, lastAt = 0;
  return {
    reasoning() {
      reasoningAt ??= performance.now();
    },
    update(value) {
      if (value.length <= text.length)
        return;
      const now = performance.now();
      if (!events) {
        firstAt = now;
        firstLength = value.length;
      }
      text = value;
      lastAt = now;
      events++;
    },
    result(usage) {
      if (!events)
        return;
      const ttftMs = firstAt - startedAt;
      const total = estimateTokens(text), share = (total - estimateTokens(text.slice(0, firstLength))) / total;
      const reported = outputUsage(usage), covers = (count) => count >= USAGE_RATIO[0] * total;
      const plausible = (count) => covers(count) && count <= USAGE_RATIO[1] * total;
      let tokens = total * share, windowMs = lastAt - firstAt, estimated = true;
      if (reported?.reasoning !== undefined) {
        const visible = reported.output - reported.reasoning;
        if (plausible(visible)) {
          tokens = visible * share;
          estimated = false;
        }
      } else if (reported && reasoningAt !== undefined && reasoningAt < firstAt) {
        if (covers(reported.output)) {
          tokens = reported.output;
          windowMs = lastAt - reasoningAt;
          estimated = false;
        }
      } else if (reported && plausible(reported.output)) {
        tokens = reported.output * share;
        estimated = false;
      }
      if (events < MIN_EVENTS || windowMs < MIN_WINDOW_MS || tokens < MIN_TOKENS)
        return { ttftMs };
      return { ttftMs, tokensPerSecond: tokens * 1000 / windowMs, ...estimated ? { estimated } : {} };
    }
  };
}

// shared/completion.ts
var coded2 = (message, code, extra) => Object.assign(new Error(message), { code }, extra);
function isObject(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
function object(value) {
  return isObject(value) ? value : {};
}
function array(value) {
  return Array.isArray(value) ? value.map(object) : [];
}
function string(value) {
  return typeof value === "string" ? value : "";
}
function errorDetail(data, fallback) {
  const value = data.error ?? object(data.response).error;
  const error = isObject(value) ? value : data;
  const message = string(value) || string(error.message) || string(data.message) || string(data.detail);
  const code = string(error.code) || string(error.type);
  const param = string(error.param);
  return [message || fallback, code && code !== "error" && `code=${code}`, param && `param=${param}`].filter(Boolean).join(`
`);
}
var outputText = (response) => array(response.output).filter((x) => x.type === "message").flatMap((x) => array(x.content)).filter((x) => x.type === "output_text").map((x) => string(x.text)).join("");
var GEMINI_BLOCK_REASONS = [
  "SAFETY",
  "RECITATION",
  "BLOCKLIST",
  "PROHIBITED_CONTENT",
  "SPII",
  "MODEL_ARMOR",
  "IMAGE_SAFETY",
  "IMAGE_PROHIBITED_CONTENT",
  "IMAGE_RECITATION"
];
function geminiContent(response) {
  const candidates = array(response.candidates);
  const candidate = candidates.find((item) => item.index === 0) ?? candidates.find((item) => item.index === undefined);
  const parts = array(object(candidate?.content).parts);
  const blocked = string(object(response.promptFeedback).blockReason);
  let finish = string(candidate?.finishReason);
  if (blocked && blocked !== "BLOCK_REASON_UNSPECIFIED" || GEMINI_BLOCK_REASONS.includes(finish))
    finish = "content_filter";
  else if (finish === "STOP")
    finish = "stop";
  else if (finish === "MAX_TOKENS")
    finish = "length";
  else if (finish === "FINISH_REASON_UNSPECIFIED")
    finish = "";
  return {
    text: parts.filter((part) => part.thought !== true).map((part) => string(part.text)).join(""),
    thinking: parts.some((part) => part.thought === true),
    finish
  };
}
async function readCompletion(response, format, onText, onProgress, maxNumbers, meter) {
  let text = "", raw = "", finish = "", terminal = false, ended = false, capped = false;
  let responseModel, responseId, providerReported, usage;
  const snapshot = () => ({
    text,
    responseModel,
    responseId,
    usage,
    providerReported,
    finishReason: finish || undefined,
    capped,
    completion: capped ? "truncated" : terminal && ["stop", "end_turn", "completed"].includes(finish) ? "complete" : ["length", "max_tokens", "incomplete", "max_output_tokens"].includes(finish) || ended && !terminal && text.length > 0 ? "truncated" : "unknown"
  });
  const report = () => onProgress?.(snapshot());
  const metadata = (value) => {
    const d = object(value);
    const model = format === "gemini" ? d.modelVersion : d.model;
    const id = format === "gemini" ? d.responseId : d.id;
    if (typeof model === "string")
      responseModel = model;
    if (typeof id === "string")
      responseId = id;
    if (typeof d.provider === "string")
      providerReported = d.provider;
    else if (format === "responses" && !providerReported) {
      const endpoints = object(object(d.openrouter_metadata).endpoints);
      const selected = array(endpoints.available).find((endpoint) => endpoint.selected === true);
      if (typeof selected?.provider === "string")
        providerReported = selected.provider;
    }
    if (format === "gemini" && d.usageMetadata)
      usage = { ...object(usage), ...object(d.usageMetadata) };
    else if (d.usage)
      usage = d.usage;
  };
  const emit = (part) => {
    raw += part;
    meter?.update(raw);
    if (capped)
      return;
    text += part;
    onText?.(text);
    report();
    if (maxNumbers === undefined)
      return;
    const numbers = parseNumbers(text.replace(/\d+$/, ""));
    if (numbers.length >= maxNumbers) {
      text = numbers.slice(0, maxNumbers).join(", ");
      capped = true;
    }
  };
  try {
    if (!response.ok) {
      let d;
      try {
        d = object(await response.json());
      } catch {
        throw coded2(`代理不可用（HTTP ${response.status}），请确认站点包含 API 代理函数`, "proxy_unavailable", { httpStatus: response.status });
      }
      metadata(d);
      const error = object(d.error);
      throw coded2(`HTTP ${response.status}：${errorDetail(d, "请求失败")}`, error.code === "upstream_not_api" ? "upstream_not_api" : "http", { httpStatus: response.status });
    }
    if (!response.headers.get("content-type")?.includes("text/event-stream")) {
      let d;
      try {
        d = object(await response.json());
      } catch {
        throw coded2("接口未返回 JSON 或 SSE，请检查部署是否包含 API Function", "not_json");
      }
      metadata(d);
      if (d.error || d.type === "error")
        throw coded2(errorDetail(d, "上游调用失败"), "http");
      if (format === "responses") {
        text = outputText(d);
        finish = string(d.status);
        terminal = d.status === "completed";
      } else if (format === "anthropic") {
        text = array(d.content).filter((x) => x.type === "text").map((x) => string(x.text)).join("");
        finish = string(d.stop_reason);
        terminal = true;
      } else if (format === "gemini") {
        const content = geminiContent(d);
        text = content.text;
        finish = content.finish;
        terminal = !!finish;
      } else {
        const c = array(d.choices)[0] ?? {}, message = object(c.message);
        text = string(message.content);
        finish = message.refusal ? "refusal" : string(c.finish_reason);
        terminal = true;
      }
      onText?.(text);
      report();
    } else {
      if (!response.body)
        throw coded2("接口未返回流式正文", "no_stream_body");
      const reader = response.body.getReader(), decoder = new TextDecoder;
      let buffer = "";
      const event = (frame) => {
        const payload = frame.split(/\r?\n/).filter((l) => l.startsWith("data:")).map((l) => l.slice(5).replace(/^ /, "")).join(`
`);
        if (!payload)
          return;
        if (payload.trim() === "[DONE]") {
          terminal = true;
          report();
          return;
        }
        let d;
        try {
          d = object(JSON.parse(payload));
        } catch {
          throw coded2("流式数据不是有效的 JSON", "bad_stream_json");
        }
        const previousUsage = usage;
        metadata(d);
        metadata(d.response);
        if (d.error || d.type === "error")
          throw coded2(errorDetail(d, "上游流式调用失败"), "upstream_stream_error");
        if (format === "openai") {
          const choices = array(d.choices), c = choices.find((c) => c.index === 0) ?? choices[0] ?? {}, delta = object(c.delta);
          if (delta.reasoning_content || delta.reasoning)
            meter?.reasoning();
          if (delta.refusal)
            finish = "refusal";
          if (c.finish_reason)
            finish = string(c.finish_reason);
          if (typeof delta.content === "string")
            emit(delta.content);
        } else if (format === "anthropic") {
          const block = object(d.content_block), delta = object(d.delta);
          if (d.type === "message_start")
            metadata(d.message);
          if (block.type === "thinking" || block.type === "redacted_thinking" || delta.type === "thinking_delta")
            meter?.reasoning();
          if (d.type === "content_block_start" && block.type === "text" && block.text)
            emit(string(block.text));
          if (d.type === "content_block_delta" && delta.type === "text_delta")
            emit(string(delta.text));
          if (d.type === "message_delta") {
            finish = string(delta.stop_reason) || finish;
            usage = { ...object(previousUsage), ...object(d.usage) };
          }
          if (d.type === "message_stop")
            terminal = true;
        } else if (format === "gemini") {
          const content = geminiContent(d);
          if (content.thinking)
            meter?.reasoning();
          if (content.finish) {
            finish = content.finish;
            terminal = true;
          }
          if (content.text && finish !== "content_filter")
            emit(content.text);
        } else {
          if (string(d.type).startsWith("response.reasoning"))
            meter?.reasoning();
          if (d.type === "response.output_text.delta")
            emit(string(d.delta));
          if (d.type === "response.output_item.done" && !text) {
            const fallback = outputText({ output: [d.item] });
            if (fallback)
              emit(fallback);
          }
          const type = string(d.type), response = object(d.response);
          if (["response.completed", "response.failed", "response.incomplete"].includes(type)) {
            finish = string(response.status) || type.slice(9);
            terminal = type === "response.completed";
            const full = outputText(response);
            if (full && !capped) {
              text = full;
              onText?.(text);
            }
            report();
            if (!terminal)
              throw coded2(errorDetail(response, "Responses 输出未完整结束"), "responses_incomplete");
          }
        }
        report();
      };
      let deadline = Infinity, draining = true, finishAtCap = "";
      const reading = () => !terminal && (!capped || !!meter && draining);
      const handle = (frame) => {
        if (!capped)
          return event(frame);
        try {
          event(frame);
        } catch {
          draining = false;
        }
      };
      try {
        while (reading()) {
          if (capped && deadline === Infinity) {
            deadline = performance.now() + USAGE_GRACE_MS;
            finishAtCap = finish;
          }
          const chunk = await readBefore(reader, deadline);
          if (!chunk)
            break;
          const { done, value } = chunk;
          buffer += done ? decoder.decode() : decoder.decode(value, { stream: true });
          let match;
          while (reading() && (match = /\r?\n\r?\n/.exec(buffer))) {
            handle(buffer.slice(0, match.index));
            buffer = buffer.slice(match.index + match[0].length);
          }
          if (done) {
            if (reading() && buffer.trim())
              handle(buffer);
            break;
          }
        }
        if (deadline !== Infinity)
          finish = finishAtCap;
      } finally {
        reader.cancel().catch(() => {});
        reader.releaseLock();
      }
    }
    ended = true;
    if (["refusal", "content_filter"].includes(finish))
      throw coded2("渠道拒绝了此请求", "refused");
    if (!capped && snapshot().completion !== "complete")
      throw coded2("输出未完整结束，本条不计入检测或入库", "incomplete");
    if (maxNumbers !== undefined && !capped) {
      const numbers = parseNumbers(text);
      if (numbers.length > maxNumbers) {
        text = numbers.slice(0, maxNumbers).join(", ");
        capped = true;
      }
    }
    if (!text)
      throw coded2("输出未完整结束，本条不计入检测或入库", "incomplete");
    return snapshot();
  } catch (error) {
    ended = true;
    report();
    const failure = error instanceof Error ? error : new Error(String(error));
    Object.assign(failure, { completionDetails: { ...snapshot(), finish, terminal } });
    throw failure;
  }
}


// shared/tokenizer-posterior.ts
var TOKENIZER_MODEL = {
  prior: { known: 0.8, relative: 0.1, alien: 0.1 },
  knownRates: [[0.02, 0.4], [0.06, 0.4], [0.15, 0.2]],
  relativeRates: [[0.2, 0.3], [0.4, 0.4], [0.7, 0.3]],
  narrow: 0.02,
  wide: 0.85,
  floor: 0.000001,
  offsetWindow: 3,
  alienSpread: 0.15,
  minimumProbes: 4,
  maximumProbes: 20,
  stopAt: 0.99,
  minimumGain: 0.0001,
  planned: 24
};
var logSumExp = (values) => {
  const top = Math.max(...values);
  return top === -Infinity ? top : top + Math.log(values.reduce((sum, value) => sum + Math.exp(value - top), 0));
};
var logGeometric = (distance, p) => Math.log((1 - p) / (1 + p)) + Math.abs(distance) * Math.log(p);
var logResidual = (distance, rate) => logSumExp([
  Math.log(1 - rate) + logGeometric(distance, TOKENIZER_MODEL.narrow),
  Math.log(rate) + logGeometric(distance, TOKENIZER_MODEL.wide),
  Math.log(TOKENIZER_MODEL.floor)
]);
var nearest = (delta, allowed) => allowed.reduce((best, value) => Math.abs(delta - value) < Math.abs(best) ? delta - value : best, Infinity);
var prepared = new WeakMap;
function prepare(bank) {
  let cached = prepared.get(bank);
  if (!cached) {
    const index = new Map(bank.probes.map((probe, j) => [probe.id, j]));
    const values = bank.classes.map((item) => item.counts.map((value, j) => item.alternatives?.[j] ?? [value]));
    const alienScale = bank.probes.map((_, j) => {
      const sorted = bank.classes.map((item) => item.counts[j]).sort((a, b) => a - b);
      return Math.exp(-1 / Math.max(1.5, TOKENIZER_MODEL.alienSpread * sorted[Math.floor(sorted.length / 2)]));
    });
    cached = { index, values, alienScale };
    prepared.set(bank, cached);
  }
  return cached;
}
function data(bank, observations) {
  const { index } = prepare(bank);
  return observations.map((observation) => {
    if (observation.probe === null)
      return { j: -1, tokens: observation.tokens };
    const j = index.get(observation.probe);
    if (j === undefined)
      throw new Error(`Probe text ${observation.probe} is not in the tokenizer bank.`);
    return { j, tokens: observation.tokens };
  });
}
var offsets = (baseline) => Array.from({ length: 2 * TOKENIZER_MODEL.offsetWindow + 1 }, (_, i) => baseline - TOKENIZER_MODEL.offsetWindow + i);
var allowedOf = (prepared, c, j) => j === -1 ? [0] : prepared.values[c][j];
var BASELINE_RATE = TOKENIZER_MODEL.knownRates[0][0];
function classEvidence(prepared, rows, c, grid, baseline) {
  const terms = [];
  let best = { log: -Infinity, offset: baseline };
  const prior = -Math.log(2 * TOKENIZER_MODEL.offsetWindow + 1);
  for (const offset of offsets(baseline)) {
    const residuals = rows.map((row) => nearest(row.tokens - offset, allowedOf(prepared, c, row.j)));
    for (const [rate, weight] of grid) {
      const log = residuals.reduce((sum, value, i) => sum + logResidual(value, rows[i].j === -1 ? BASELINE_RATE : rate), 0);
      terms.push(prior + Math.log(weight) + log);
      if (log > best.log)
        best = { log, offset };
    }
  }
  return { log: logSumExp(terms), offset: best.offset };
}
function alienEvidence(prepared, rows, size, baseline) {
  const prior = -Math.log(2 * TOKENIZER_MODEL.offsetWindow + 1);
  return logSumExp(offsets(baseline).map((offset) => prior + rows.reduce((sum, row) => {
    if (row.j === -1)
      return sum + logResidual(row.tokens - offset, BASELINE_RATE);
    const density = prepared.values.reduce((total, _, c) => total + Math.exp(logGeometric(nearest(row.tokens - offset, prepared.values[c][row.j]), prepared.alienScale[row.j])), 0) / size;
    return sum + Math.log(density + TOKENIZER_MODEL.floor);
  }, 0)));
}
function tokenizerPosterior(bank, observations) {
  const rows = data(bank, observations);
  const first = rows.find((row) => row.j === -1);
  if (!first)
    return null;
  const state = prepare(bank), size = bank.classes.length, prior = TOKENIZER_MODEL.prior;
  const known = bank.classes.map((_, c) => classEvidence(state, rows, c, TOKENIZER_MODEL.knownRates, first.tokens));
  const relative = bank.classes.map((_, c) => classEvidence(state, rows, c, TOKENIZER_MODEL.relativeRates, first.tokens));
  const logs = {
    known: known.map((item) => Math.log(prior.known / size) + item.log),
    relative: relative.map((item) => Math.log(prior.relative / size) + item.log),
    alien: Math.log(prior.alien) + alienEvidence(state, rows, size, first.tokens)
  };
  const evidence = logSumExp([...logs.known, ...logs.relative, logs.alien]);
  const probes = rows.filter((row) => row.j !== -1);
  const classes = bank.classes.map((item, c) => ({
    id: item.id,
    exact: Math.exp(logs.known[c] - evidence),
    related: Math.exp(logs.relative[c] - evidence),
    matched: probes.filter((row) => nearest(row.tokens - known[c].offset, state.values[c][row.j]) === 0).length,
    compared: probes.length,
    overhead: known[c].offset
  })).sort((a, b) => b.exact + b.related - a.exact - a.related);
  const labs = new Map;
  for (const [c, item] of bank.classes.entries()) {
    const lab = labs.get(item.lab) ?? { lab: item.lab, lab_name: item.lab_name, total: 0 };
    lab.total += Math.exp(logs.known[c] - evidence) + Math.exp(logs.relative[c] - evidence);
    labs.set(item.lab, lab);
  }
  const alien = Math.exp(logs.alien - evidence);
  return {
    classes,
    alien,
    answered: probes.length,
    unknown: alien + classes.reduce((sum, score) => sum + score.related, 0),
    labs: [...labs.values()].sort((a, b) => b.total - a.total)
  };
}
var PLAN_RATE = { known: 0.06, relative: 0.4 };
var PLAN_WINDOW = 24;
var densityTables = new Map;
function densityOf(distance, rate) {
  let table = densityTables.get(rate);
  if (!table) {
    table = Float64Array.from({ length: 2048 }, (_, d) => Math.exp(logResidual(d, rate)));
    densityTables.set(rate, table);
  }
  return table[Math.min(Math.abs(distance), 2047)];
}
var plans = new WeakMap;
function rootsOf(bank, state, atom, j) {
  let tables = plans.get(bank);
  if (!tables) {
    tables = bank.probes.map((_, p) => {
      const values = state.values.map((item) => item[p][0]);
      const low = Math.min(...values) - PLAN_WINDOW;
      return { low, size: Math.max(...values) + PLAN_WINDOW - low + 1, roots: new Map };
    });
    plans.set(bank, tables);
  }
  const plan = tables[j], key = `${atom.kind}:${atom.c}`;
  let roots = plan.roots.get(key);
  if (!roots) {
    const raw = Float64Array.from({ length: plan.size }, (_, i) => {
      const y = plan.low + i;
      if (atom.kind !== "alien")
        return densityOf(y - state.values[atom.c][j][0], PLAN_RATE[atom.kind]);
      return state.values.reduce((sum, item) => sum + Math.exp(logGeometric(y - item[j][0], state.alienScale[j])), 0);
    });
    const norm = raw.reduce((sum, value) => sum + value, 0);
    roots = raw.map((value) => Math.sqrt(value / norm));
    plan.roots.set(key, roots);
  }
  return roots;
}
var dot = (a, b) => {
  let sum = 0;
  for (let i = 0;i < a.length; i++)
    sum += a[i] * b[i];
  return sum;
};
var initialPlans = new WeakMap;
function nextProbes(bank, posterior, asked, count) {
  const initial = !posterior && asked.size === 0 ? initialPlans.get(bank)?.get(count) : undefined;
  if (initial)
    return [...initial];
  const state = prepare(bank);
  const position = new Map(bank.classes.map((item, c) => [item.id, c]));
  const scores = posterior?.classes.slice(0, TOKENIZER_MODEL.planned) ?? bank.classes.map((item) => ({ id: item.id, exact: 1, related: 0 }));
  const atoms = [];
  for (const score of scores) {
    const c = position.get(score.id);
    atoms.push({ group: score.id, weight: score.exact, kind: "known", c });
    if (score.related > 0)
      atoms.push({ group: "unknown", weight: score.related, kind: "relative", c });
  }
  if (posterior && posterior.alien > 0)
    atoms.push({ group: "unknown", weight: posterior.alien, kind: "alien", c: -1 });
  const total = atoms.reduce((sum, atom) => sum + atom.weight, 0) || 1;
  const pairs = [];
  for (let a = 0;a < atoms.length; a++) {
    for (let b = a + 1;b < atoms.length; b++) {
      if (atoms[a].group !== atoms[b].group)
        pairs.push({ a, b, weight: Math.sqrt(atoms[a].weight * atoms[b].weight) / total });
    }
  }
  const candidates = bank.probes.map((probe, j) => ({ id: probe.id, j })).filter((candidate) => !asked.has(candidate.id));
  const coefficients = new Map(candidates.map(({ id, j }) => {
    const roots = atoms.map((atom) => rootsOf(bank, state, atom, j));
    return [id, pairs.map(({ a, b }) => dot(roots[a], roots[b]))];
  }));
  const remaining = pairs.map(() => 1);
  const chosen = [];
  while (chosen.length < count) {
    let best;
    for (const { id } of candidates) {
      if (chosen.includes(id))
        continue;
      const bc = coefficients.get(id);
      const gain = pairs.reduce((sum, pair, t) => sum + pair.weight * remaining[t] * (1 - bc[t]), 0);
      if (!best || gain > best.gain)
        best = { id, gain };
    }
    if (!best || best.gain < TOKENIZER_MODEL.minimumGain)
      break;
    chosen.push(best.id);
    const bc = coefficients.get(best.id);
    bc.forEach((value, t) => {
      remaining[t] *= value;
    });
  }
  if (!posterior && asked.size === 0) {
    const cache = initialPlans.get(bank) ?? new Map;
    cache.set(count, [...chosen]);
    initialPlans.set(bank, cache);
  }
  return chosen;
}
var normalizeModel = (model) => model.trim().toLowerCase().replace(/^.*\//, "").replace(/:.*$/, "");
function expectedClasses(bank, model) {
  const id = normalizeModel(model);
  if (!id)
    return null;
  const vendor = bank.api_models.find((entry) => new RegExp(entry.pattern, "i").test(id));
  if (vendor)
    return { expected: vendor.class ? [vendor.class] : [], vendor: vendor.vendor, firstParty: true };
  const classes = bank.classes.filter((item) => item.aliases.some((alias) => new RegExp(alias, "i").test(id)));
  return classes.length ? { expected: classes.map((item) => item.id), vendor: classes[0].lab_name, firstParty: false } : null;
}
var classPosterior = (posterior, classes, relatives) => posterior.classes.filter((score) => classes.includes(score.id)).reduce((sum, score) => sum + score.exact + (relatives ? score.related : 0), 0);
function tokenizerVerdict(bank, posterior, model = "") {
  const byExact = posterior.classes.reduce((best, score) => score.exact > best.exact ? score : best);
  const byRelated = posterior.classes.reduce((best, score) => score.related > best.related ? score : best);
  const [kind, top, confidence] = byExact.exact >= posterior.unknown ? ["exact", byExact, byExact.exact] : byRelated.related >= posterior.alien ? ["related", byRelated, byRelated.related] : ["unknown", posterior.classes[0], posterior.unknown];
  const expected = model ? expectedClasses(bank, model) : null;
  let claim = null;
  if (expected) {
    const probability = expected.expected.length ? classPosterior(posterior, expected.expected, !expected.firstParty) : posterior.unknown;
    claim = { ...expected, probability, status: probability >= 0.9 ? "consistent" : probability <= 0.1 ? "inconsistent" : "uncertain" };
  }
  return { kind, top, confidence, claim };
}
function probingDone(posterior, maximum = TOKENIZER_MODEL.maximumProbes) {
  if (posterior.answered >= maximum)
    return true;
  if (posterior.answered < TOKENIZER_MODEL.minimumProbes)
    return false;
  const top = posterior.classes[0];
  return Math.max(top.exact, posterior.unknown) >= TOKENIZER_MODEL.stopAt;
}

// shared/tokenizer-bank.ts
function assertTokenizerBank(value) {
  const bank = value;
  if (bank?.schema !== "tokenizer-bank-v1")
    throw new Error("The tokenizer bank schema must be tokenizer-bank-v1.");
  if (!Array.isArray(bank.probes) || !bank.probes.length || !Array.isArray(bank.classes) || bank.classes.length < 2) {
    throw new Error("The tokenizer bank needs a nonempty probes array and a classes array with two or more classes.");
  }
  if (typeof bank.wrapper?.prefix !== "string" || typeof bank.wrapper?.suffix !== "string") {
    throw new Error("The tokenizer bank needs wrapper.prefix and wrapper.suffix strings.");
  }
  const ids = new Set;
  for (const item of bank.classes) {
    if (ids.has(item.id))
      throw new Error(`Tokenizer class ${item.id} occurs more than one time in the tokenizer bank.`);
    ids.add(item.id);
    if (item.counts.length !== bank.probes.length || !item.counts.every(Number.isSafeInteger)) {
      throw new Error(`Tokenizer class ${item.id} needs one integer count for each probe text.`);
    }
  }
  if (!Array.isArray(bank.api_models))
    throw new Error("The tokenizer bank needs an api_models array.");
  for (const model of bank.api_models) {
    if (model.class !== null && !ids.has(model.class))
      throw new Error(`API model pattern ${model.pattern} points to class ${model.class}, which is not in the tokenizer bank.`);
  }
  const patterns = [...bank.api_models.map((model) => model.pattern), ...bank.classes.flatMap((item) => Array.isArray(item.aliases) ? item.aliases : [null])];
  for (const pattern of patterns) {
    if (typeof pattern !== "string")
      throw new Error("Each tokenizer class needs an aliases array.");
    try {
      new RegExp(pattern, "i");
    } catch (error) {
      throw new Error(`Pattern ${pattern} in the tokenizer bank is not a valid regular expression: ${error.message}`);
    }
  }
}
var wrapProbe = (bank, text) => bank.wrapper.prefix + text + bank.wrapper.suffix;

// shared/tokenizer-usage.ts
var coded3 = (message, code, extra) => Object.assign(new Error(message), { code }, extra);
var object2 = (value) => value !== null && typeof value === "object" && !Array.isArray(value) ? value : {};
var count = (value) => typeof value === "number" && Number.isSafeInteger(value) && value >= 0 ? value : undefined;
var text = (value) => typeof value === "string" ? value : "";
function inputTokens(usage, format) {
  const value = object2(usage);
  if (format === "openai")
    return count(value.prompt_tokens);
  if (format === "gemini")
    return count(value.promptTokenCount);
  const base = count(value.input_tokens);
  if (format === "responses" || base === undefined)
    return base;
  return base + (count(value.cache_creation_input_tokens) ?? 0) + (count(value.cache_read_input_tokens) ?? 0);
}
function parse(payload) {
  try {
    return object2(JSON.parse(payload));
  } catch {
    throw coded3("The API response is not valid JSON.", "bad_stream_json");
  }
}
function httpError(status, body) {
  const trimmed = body.trim();
  let data = {};
  if (trimmed.startsWith("{")) {
    try {
      data = object2(JSON.parse(trimmed));
    } catch {
      data = {};
    }
  }
  const error = object2(data.error);
  const detail = text(error.message) || text(data.message) || trimmed.slice(0, 300);
  return coded3(`HTTP ${status}${detail ? `: ${detail}` : ""}`, error.code === "upstream_not_api" ? "upstream_not_api" : "http", { httpStatus: status });
}
async function readUsage(response, format) {
  if (!response.ok)
    throw httpError(response.status, await response.text());
  const usage = {};
  let responseModel, terminal = false;
  const merge = (value) => {
    for (const [key, field] of Object.entries(object2(value)))
      if (count(field) !== undefined)
        usage[key] = field;
  };
  const accept = (data) => {
    if (data.error || data.type === "error")
      throw coded3(text(object2(data.error).message) || text(data.message) || "The API stream sent an error event.", "upstream_stream_error");
    const response = object2(data.response), message = object2(data.message);
    if (format === "gemini") {
      responseModel = text(data.modelVersion) || responseModel;
      merge(data.usageMetadata);
      terminal ||= Boolean(geminiContent(data).finish);
      return;
    }
    if (format === "responses" && (data.type === "response.failed" || response.status === "failed")) {
      throw coded3(text(object2(response.error).message) || "The API reported a failed response.", "upstream_stream_error");
    }
    responseModel = text(data.model) || text(response.model) || text(message.model) || responseModel;
    if (format === "anthropic") {
      merge(message.usage);
      if (data.type !== "message_start")
        merge(data.usage);
    } else if (format === "responses")
      merge(data.usage ?? response.usage);
    else if (data.usage)
      merge(data.usage);
    terminal ||= data.type === "message_stop" || data.type === "response.completed" || data.type === "response.incomplete";
  };
  if (!response.headers.get("content-type")?.includes("text/event-stream"))
    accept(parse(await response.text()));
  else {
    if (!response.body)
      throw coded3("The API stream has no body.", "no_stream_body");
    const reader = response.body.getReader(), decoder = new TextDecoder;
    let buffer = "";
    const frame = (value) => {
      const payload = value.split(/\r?\n/).filter((line) => line.startsWith("data:")).map((line) => line.slice(5).replace(/^ /, "")).join(`
`);
      if (payload.trim() === "[DONE]")
        terminal = true;
      else if (payload)
        accept(parse(payload));
    };
    const settled = () => terminal && inputTokens(usage, format) !== undefined;
    try {
      while (!settled()) {
        const { done, value } = await reader.read();
        buffer += done ? decoder.decode() : decoder.decode(value, { stream: true });
        let match;
        while (!settled() && (match = /\r?\n\r?\n/.exec(buffer))) {
          frame(buffer.slice(0, match.index));
          buffer = buffer.slice(match.index + match[0].length);
        }
        if (done) {
          if (!settled() && buffer.trim())
            frame(buffer);
          break;
        }
      }
    } finally {
      reader.cancel().catch(() => {});
      reader.releaseLock();
    }
  }
  const tokens = inputTokens(usage, format);
  if (tokens === undefined)
    throw coded3("The API response has no input token count in usage. The tokenizer probe needs this count.", "no_usage");
  return { inputTokens: tokens, responseModel };
}

// shared/tokenizer-probe.ts
var PROBE_OUTPUT_TOKENS = 16;
var PROBE_TIMEOUT_MS = 90000;
var coded4 = (message, code, extra) => Object.assign(new Error(message), { code }, extra);
function tokenizerReport(run, bank, meta) {
  return {
    schema: "fpd-tokenizer-v1",
    created_at: new Date(meta.createdAt).toISOString(),
    model: meta.model || undefined,
    bank: { generated_at: bank.generated_at, classes: bank.classes.length, probes: bank.probes.length, archive_manifest_sha256: bank.source.archive_manifest_sha256 },
    cancelled: run.error?.code === "aborted",
    error: run.error ? { code: run.error.code, message: run.error.message, http_status: run.error.httpStatus } : undefined,
    baseline_drift: run.baselineDrift,
    steps: run.steps,
    observations: run.observations,
    verdict: run.verdict,
    unknown: run.posterior?.unknown,
    labs: run.posterior?.labs.slice(0, 5),
    classes: run.posterior?.classes.slice(0, 10)
  };
}
function probeBody(config, bank, text) {
  const body = completionBody({ ...config, effort: config.format === "anthropic" ? "" : config.effort }, wrapProbe(bank, text));
  if (config.format === "anthropic")
    body.max_tokens = PROBE_OUTPUT_TOKENS;
  else
    delete body[config.format === "responses" ? "max_output_tokens" : "max_tokens"];
  if (config.format === "openai" && body.stream)
    body.stream_options = { include_usage: true };
  return body;
}
function failure(error, signal, timeout, timeoutMs, key) {
  if (signal?.aborted)
    return coded4("The probe request was stopped.", "aborted");
  if (timeout.aborted)
    return coded4(`The API did not answer within ${timeoutMs / 1000} seconds.`, "timeout");
  if (error instanceof TypeError)
    return coded4("Cannot connect to the API. Check the base URL and the network.", "network");
  const known = error instanceof Error ? error : coded4(String(error), "network");
  if (key)
    known.message = known.message.replaceAll(key, "[REDACTED]");
  return known;
}
async function probeTokenizer(config, bank, options) {
  const concurrency = Math.max(1, options.concurrency ?? 4);
  const maximum = options.maximumProbes ?? TOKENIZER_MODEL.maximumProbes;
  const run = { steps: [], observations: [], posterior: null, verdict: null, baselineDrift: false };
  const texts = new Map(bank.probes.map((probe) => [probe.id, probe.text]));
  const asked = new Set;
  const emit = () => options.onUpdate?.({ ...run, steps: run.steps.map((step) => ({ ...step })), observations: [...run.observations] });
  async function ask(probe) {
    const text = probe === null ? "" : texts.get(probe);
    if (text === undefined)
      throw new Error(`Probe text ${probe} is not in the tokenizer bank.`);
    const step = { probe, state: "requesting" };
    run.steps.push(step);
    if (probe !== null)
      asked.add(probe);
    emit();
    const timeoutMs = options.timeoutMs ?? PROBE_TIMEOUT_MS;
    const timeout = AbortSignal.timeout(timeoutMs);
    const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout;
    try {
      const body = probeBody(config, bank, text);
      const usage = await readUsage(await options.transport(options.url, config, body, signal), config.format);
      Object.assign(step, { state: "done", tokens: usage.inputTokens, responseModel: usage.responseModel });
      run.observations.push({ probe, tokens: usage.inputTokens, responseModel: usage.responseModel });
      run.posterior = tokenizerPosterior(bank, run.observations);
    } catch (error) {
      const reason = failure(error, options.signal, timeout, timeoutMs, config.apiKey);
      Object.assign(step, { state: "failed", error: reason.message, errorCode: reason.code, httpStatus: reason.httpStatus });
      run.error ??= reason;
    }
    emit();
  }
  const batch = async (probes) => {
    await Promise.all(probes.map(ask));
    return !run.error;
  };
  if (await batch([null, ...nextProbes(bank, null, asked, Math.min(concurrency - 1, maximum))])) {
    while (run.posterior && !probingDone(run.posterior, maximum)) {
      const next = nextProbes(bank, run.posterior, asked, Math.min(concurrency, maximum - run.posterior.answered));
      if (!next.length || !await batch(next))
        break;
    }
    if (!run.error && await batch([null])) {
      const baselines = run.observations.filter((observation) => observation.probe === null).map((observation) => observation.tokens);
      run.baselineDrift = new Set(baselines).size > 1;
    }
  }
  if (run.posterior && run.posterior.answered > 0)
    run.verdict = tokenizerVerdict(bank, run.posterior, config.model);
  emit();
  return run;
}

function requestEndpoint(config) {
  let url;
  try {
    url = new URL(config.baseUrl);
  } catch {
    throw new Error("请输入有效的接口地址 (HTTP/HTTPS URL)");
  }
  if (!["https:", "http:"].includes(url.protocol) || url.username || url.password || url.hash) {
    throw new Error("接口地址仅支持不含账号密码与锚点的 HTTP/HTTPS URL");
  }
  if (config.format === "gemini")
    return geminiEndpoint(url, config.model, config.stream);
  if (url.search)
    throw new Error("接口地址不应包含查询参数");
  const suffix = config.format === "responses" ? "/responses" : config.format === "anthropic" ? "/messages" : "/chat/completions";
  const path = url.pathname.replace(/\/+$/, "");
  if (geminiMethod.test(path) || /\/(responses|messages|chat\/completions)$/.test(path) && !path.endsWith(suffix)) {
    throw new Error("接口地址后缀与所选接口协议不匹配");
  }
  url.pathname = path.endsWith(suffix) ? path : (path || "/v1") + suffix;
  return url.href;
}

// shared/model-list.ts
var COMPLETION_SUFFIXES = ["/chat/completions", "/responses", "/messages"];
var LIST_TIMEOUT_MS = 30000;
var MAX_PAGES = 20;
var MAX_MODELS = 5000;
var KNOWN_EFFORTS = ["none", "minimal", "low", "medium", "high", "xhigh", "max"];
var GENERIC_EFFORTS = ["minimal", "low", "medium", "high"];
var OPENAI_FULL_EFFORTS = ["none", "minimal", "low", "medium", "high", "xhigh"];
var CLASSIC_O_SERIES = ["low", "medium", "high"];
var LOW_HIGH = ["low", "high"];
var DEFAULT_REASONING_PARAMETERS = new Set(["reasoning", "reasoning_effort", "effort"]);
var FORMAT_REASONING_PARAMETERS = {
  openai: new Set(["reasoning_effort"]),
  responses: new Set(["reasoning", "reasoning_effort", "effort"]),
  anthropic: new Set(["effort", "reasoning_effort"]),
  gemini: new Set(["reasoning", "reasoning_effort", "effort"])
};
function modelsEndpoint(baseUrl) {
  let url;
  try {
    url = new URL(baseUrl);
  } catch {
    throw coded("请输入有效的 Base URL", "invalid_base_url");
  }
  if (!(url.protocol === "https:" || url.protocol === "http:" && isLocalApiUrl(url)) || url.username || url.password || url.search || url.hash) {
    throw coded("Base URL 格式不正确", "invalid_base_url");
  }
  let base = url.href.replace(/\/$/, "");
  let stripped = false;
  for (const suffix of COMPLETION_SUFFIXES) {
    if (base.endsWith(suffix)) {
      base = base.slice(0, -suffix.length);
      stripped = true;
      break;
    }
  }
  if (base.endsWith("/models"))
    return base;
  if (stripped || /\/v\d+(?:alpha|beta)?$/i.test(base))
    return `${base}/models`;
  return `${base}/v1/models`;
}
function modelsPageUrl(url, page) {
  if (!page?.afterId)
    return url;
  const next = new URL(url);
  next.searchParams.set(page.param ?? "after_id", page.afterId);
  return next.href;
}
var directModelsTransport = (url, config, signal, page) => {
  const headers = { Accept: "application/json" };
  if (config.format === "anthropic") {
    if (config.apiKey)
      headers["x-api-key"] = config.apiKey;
    headers["anthropic-version"] = "2023-06-01";
  } else if (config.format === "gemini") {
    if (config.apiKey)
      headers["x-goog-api-key"] = config.apiKey;
  } else if (config.apiKey) {
    headers.Authorization = `Bearer ${config.apiKey}`;
  }
  return fetch(modelsPageUrl(url, page), { method: "GET", headers, signal, redirect: "error" });
};
async function fetchModelList(config, transport = directModelsTransport, signal) {
  const url = modelsEndpoint(config.baseUrl);
  const timeout = AbortSignal.timeout(LIST_TIMEOUT_MS);
  const combined = signal ? AbortSignal.any([signal, timeout]) : timeout;
  const models = [];
  const seen = new Set;
  let page;
  try {
    for (let i = 0;i < MAX_PAGES && models.length < MAX_MODELS; i++) {
      const response = await transport(url, config, combined, page);
      const { models: batch, next } = await readModelListResponse(response, modelsPageUrl(url, page), config.format);
      for (const model of batch) {
        if (seen.has(model.id))
          continue;
        seen.add(model.id);
        models.push(model);
        if (models.length >= MAX_MODELS)
          break;
      }
      if (!next)
        break;
      if (page && next.afterId === page.afterId && (next.param ?? "after_id") === (page.param ?? "after_id"))
        break;
      page = next;
    }
  } catch (error) {
    if (signal?.aborted)
      throw coded("已取消请求", "aborted");
    if (timeout.aborted)
      throw coded("上游请求超时，请重试", "timeout");
    if (error instanceof TypeError)
      throw coded("API 连接失败，请检查地址和网络", "network");
    if (error instanceof Error) {
      const codedError = error;
      codedError.message = codedError.message.replaceAll(config.apiKey, "[REDACTED]");
      const details = isModelObject(codedError.completionDetails) ? codedError.completionDetails : {};
      if (!details.url)
        codedError.completionDetails = { ...details, url };
      if (typeof details.body === "string" && config.apiKey) {
        details.body = details.body.replaceAll(config.apiKey, "[REDACTED]");
        codedError.completionDetails = { ...details, url: details.url ?? url };
      }
      throw codedError;
    }
    throw coded("调用失败", "network");
  }
  return models;
}
function parseModelList(payload, format) {
  const items = modelItems(payload);
  const models = items.map((item) => listedModel(item, format)).filter((model) => model !== null);
  return { models, next: paginationCursor(payload) };
}
function resolveReasoningEfforts(id, raw, format) {
  const record = isModelObject(raw) ? raw : undefined;
  const fromApi = record ? effortsFromApi(record) : undefined;
  if (fromApi?.length)
    return { efforts: fromApi, source: "api" };
  if (record && parameterList(record) && !supportsReasoningParameter(record, format)) {
    return { efforts: [], source: "none" };
  }
  const fallback = fallbackReasoningEfforts(id);
  if (fallback.length)
    return { efforts: fallback, source: "fallback" };
  if (record && supportsReasoningParameter(record, format)) {
    return { efforts: [...GENERIC_EFFORTS], source: "fallback" };
  }
  return { efforts: [], source: "none" };
}
function fallbackReasoningEfforts(id) {
  const name = modelKey(id);
  if (/^o1(-mini|-preview|-pro)?$/.test(name) || /^o1-/.test(name))
    return [...CLASSIC_O_SERIES];
  if (/^o[34](-|$)/.test(name))
    return [...CLASSIC_O_SERIES];
  if (/^gpt-5([.-]|$)/.test(name)) {
    if (/^gpt-5\.[1-9]/.test(name))
      return ["none", ...GENERIC_EFFORTS];
    return [...GENERIC_EFFORTS];
  }
  if (/^gpt-6([.-]|$)/.test(name) || /(^|-)(sol|astra)([.-]|$)/.test(name))
    return [...OPENAI_FULL_EFFORTS];
  if (/codex/.test(name) && /gpt|codex-mini/.test(name))
    return [...GENERIC_EFFORTS];
  if (/^claude-/.test(name)) {
    if (/thinking|3-7|3\.7|(sonnet|opus|haiku)-4|claude-4/.test(name))
      return [...CLASSIC_O_SERIES];
    return [];
  }
  if (/deepseek-(r1|reasoner)|deepseek-v3(\.\d+)?-thinking/.test(name))
    return [];
  if (/^gemini-/.test(name)) {
    if (/thinking|2\.5|2-5|^gemini-3|^gemini-4/.test(name))
      return [...CLASSIC_O_SERIES];
    return [];
  }
  if (/^grok-/.test(name)) {
    if (/grok-3-mini|grok-4|reasoning|thinking/.test(name))
      return [...LOW_HIGH];
    return [];
  }
  if (/qwq|qwen.*thinking/.test(name))
    return [...CLASSIC_O_SERIES];
  if (/kimi.*thinking|k2-thinking|k2\.5/.test(name))
    return [...CLASSIC_O_SERIES];
  return [];
}
async function readModelListResponse(response, requestUrl, format) {
  let body;
  try {
    body = await response.json();
  } catch {
    if (!response.ok) {
      throw httpFailure(response.status, `HTTP ${response.status}`, response.status === 404 ? undefined : "proxy_unavailable", requestUrl);
    }
    throw coded("接口返回的不是 JSON 或流式数据", "not_json", { completionDetails: { url: requestUrl } });
  }
  if (!response.ok) {
    const record = isModelObject(body) ? body : {};
    const error = isModelObject(record.error) ? record.error : {};
    const message = stringValue(error.message) || stringValue(record.message) || `HTTP ${response.status}`;
    const code = error.code === "upstream_not_api" ? "upstream_not_api" : isOldProxyModelsRejection(response.status, message) ? "proxy_models_unsupported" : "http";
    throw httpFailure(response.status, `HTTP ${response.status}：${message}`, code, requestUrl, bodyExcerpt(body));
  }
  const parsed = parseModelList(body, format);
  if (isEmptyPayload(body) && !parsed.models.length) {}
  return parsed;
}
function isOldProxyModelsRejection(status, message) {
  return status === 400 && /must contain a model|API protocol is not supported|API request must contain/i.test(message);
}
function httpFailure(status, message, code = "http", url, body) {
  return coded(message, code, { httpStatus: status, completionDetails: { url, body } });
}
var BODY_EXCERPT = 4000;
function bodyExcerpt(value) {
  const text = typeof value === "string" ? value : JSON.stringify(value, null, 2);
  if (!text)
    return "";
  return text.length > BODY_EXCERPT ? `${text.slice(0, BODY_EXCERPT)}…` : text;
}
function modelItems(payload) {
  if (Array.isArray(payload))
    return payload;
  if (!isModelObject(payload))
    return [];
  if (Array.isArray(payload.data))
    return payload.data;
  if (Array.isArray(payload.models))
    return payload.models;
  if (isModelObject(payload.data) && Array.isArray(payload.data.data))
    return payload.data.data;
  return [];
}
function listedModel(item, format) {
  if (typeof item === "string") {
    const id = item.trim();
    if (!id)
      return null;
    const { efforts, source } = resolveReasoningEfforts(id, undefined, format);
    return { id, efforts, effortSource: source };
  }
  if (!isModelObject(item))
    return null;
  const id = stringValue(item.id) || stringValue(item.model) || stringValue(item.model_id) || stringValue(item.modelId) || stringValue(item.name);
  if (!id)
    return null;
  const display = stringValue(item.display_name) || stringValue(item.displayName) || stringValue(item.name) || stringValue(item.model_name);
  const ownedBy = stringValue(item.owned_by) || stringValue(item.ownedBy) || stringValue(item.publisher);
  const { efforts, source } = resolveReasoningEfforts(id, item, format);
  return {
    id,
    name: display && display !== id ? display : undefined,
    ownedBy: ownedBy || undefined,
    efforts,
    effortSource: source
  };
}
function paginationCursor(payload) {
  if (!isModelObject(payload))
    return;
  const lastId = stringValue(payload.last_id) || stringValue(payload.lastId);
  if ((payload.has_more === true || payload.hasMore === true) && lastId)
    return { afterId: lastId, param: "after_id" };
  const startingAfter = stringValue(payload.starting_after) || stringValue(payload.startingAfter);
  if (startingAfter)
    return { afterId: startingAfter, param: "starting_after" };
  const nextPageToken = stringValue(payload.next_page_token);
  if (nextPageToken && !/^https?:/i.test(nextPageToken))
    return { afterId: nextPageToken, param: "page_token" };
  const nextPageTokenCamel = stringValue(payload.nextPageToken);
  if (nextPageTokenCamel && !/^https?:/i.test(nextPageTokenCamel))
    return { afterId: nextPageTokenCamel, param: "pageToken" };
  const nextCursor = stringValue(payload.next_cursor);
  if (nextCursor && !/^https?:/i.test(nextCursor))
    return { afterId: nextCursor, param: "cursor" };
  return;
}
function effortsFromApi(item) {
  const buckets = [
    item.supported_reasoning_efforts,
    item.reasoning_efforts,
    item.supported_efforts,
    item.reasoning_effort
  ];
  if (isModelObject(item.reasoning)) {
    const reasoning = item.reasoning;
    buckets.push(reasoning.efforts, reasoning.supported_efforts, reasoning.effort_options, reasoning.supported_reasoning_efforts);
  }
  for (const bucket of buckets) {
    const values = normalizeEfforts(bucket);
    if (values.length)
      return values;
  }
  return;
}
function normalizeEfforts(value) {
  if (typeof value === "string") {
    const trimmed = canonicalizeEffort(value);
    return trimmed ? [trimmed] : [];
  }
  if (!Array.isArray(value))
    return [];
  const efforts = [];
  const seen = new Set;
  for (const entry of value) {
    const label = typeof entry === "string" ? entry : isModelObject(entry) ? stringValue(entry.name) || stringValue(entry.id) || stringValue(entry.value) || stringValue(entry.effort) : typeof entry === "number" && Number.isFinite(entry) ? String(entry) : "";
    const normalized = canonicalizeEffort(label);
    if (!normalized || seen.has(normalized))
      continue;
    seen.add(normalized);
    efforts.push(normalized);
  }
  return efforts;
}
function canonicalizeEffort(value) {
  const trimmed = value.trim();
  if (!trimmed)
    return "";
  const key = trimmed.toLowerCase().replace(/[\s_]+/g, "").replace("x-high", "xhigh");
  const known = KNOWN_EFFORTS.find((effort) => effort === key);
  return known ?? trimmed;
}
function parameterList(item) {
  const value = item.supported_parameters ?? item.supported_parameter ?? item.parameters;
  if (!Array.isArray(value))
    return;
  return value.map((entry) => typeof entry === "string" ? entry : isModelObject(entry) ? stringValue(entry.name) || stringValue(entry.id) : "").filter(Boolean);
}
function supportsReasoningParameter(item, format) {
  const parameters = parameterList(item);
  if (!parameters)
    return false;
  const allowed = format ? FORMAT_REASONING_PARAMETERS[format] : DEFAULT_REASONING_PARAMETERS;
  return parameters.some((parameter) => allowed.has(parameter.toLowerCase()));
}
function modelKey(id) {
  const trimmed = id.trim().toLowerCase();
  const slash = trimmed.lastIndexOf("/");
  return (slash >= 0 ? trimmed.slice(slash + 1) : trimmed).replace(/:\w+$/, "").replace(/-\d{8}$/, "");
}
function isEmptyPayload(payload) {
  if (payload == null)
    return true;
  if (Array.isArray(payload))
    return payload.length === 0;
  return isModelObject(payload) && !modelItems(payload).length;
}
function isModelObject(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
function stringValue(value) {
  return typeof value === "string" ? value.trim() : "";
}


export {
  TOKENIZER_MODEL,
  parseNumbers,
  requestedNumbers,
  completionHeaders,
  completionBody,
  geminiEndpoint,
  requestEndpoint,
  isLocalApiUrl,
  throughputMeter,
  readCompletion,
  assertTokenizerBank,
  probeTokenizer,
  tokenizerReport,
  modelsEndpoint,
  fetchModelList,
  parseModelList,
  resolveReasoningEfforts
};