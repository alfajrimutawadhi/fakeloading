package internal

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

type Generator struct {
	rng *rand.Rand
}

func NewGenerator(seed int64) *Generator {
	return &Generator{rng: rand.New(rand.NewSource(seed))}
}

func (g *Generator) Int(n int) int {
	if n <= 0 {
		return 0
	}
	return g.rng.Intn(n)
}

func (g *Generator) Float64() float64 {
	return g.rng.Float64()
}

func pick(r *rand.Rand, s []string) string {
	return s[r.Intn(len(s))]
}

func pickI(r *rand.Rand, s []int) int {
	return s[r.Intn(len(s))]
}

var (
	models = []string{
		"gpt-4o", "gpt-4.1-mini", "claude-3.5-sonnet", "llama-3.1-70b",
		"llama-3.1-8b", "mistral-large", "qwen2-72b", "mixtral-8x22b",
		"deepseek-v3", "phi-3-medium",
	}
	vstores  = []string{"pgvector", "qdrant", "weaviate", "milvus", "chroma", "pinecone", "redis-stack"}
	tools    = []string{"search", "web_fetch", "sql_query", "code_interpreter", "vector_search", "http_request", "shell", "calculator"}
	datasets = []string{
		"openassistant-v2", "c4-en", "redpajama-v1", "wiki-2024-06",
		"stackoverflow-qa", "arxiv-2024",
	}
	evals   = []string{"mmlu", "gsm8k", "humaneval", "mt-bench", "arena-hard", "gpqa"}
	regions = []string{"us-east-1", "us-west-2", "eu-west-2", "ap-southeast-1"}
	queries = []string{
		"\"revenue 2024\"", "\"vector db benchmark\"", "\"llm latency p99\"",
		"\"k8s autoscaling\"", "\"churn analysis\"", "\"q3 roadmap\"",
	}
)

func (g *Generator) slot(name string) string {
	switch name {
	case "model":
		return pick(g.rng, models)
	case "vstore":
		return pick(g.rng, vstores)
	case "tool":
		return pick(g.rng, tools)
	case "dataset":
		return pick(g.rng, datasets)
	case "eval":
		return pick(g.rng, evals)
	case "query":
		return pick(g.rng, queries)
	case "region":
		return pick(g.rng, regions)
	case "gpu":
		return pick(g.rng, []string{"A100", "H100", "L40S", "MI300X", "T4"})
	case "tok":
		return comma(200 + g.Int(4800))
	case "tps":
		return strconv.Itoa(12 + g.Int(180))
	case "ms":
		return strconv.Itoa(40 + g.Int(900))
	case "pct":
		return strconv.Itoa(35 + g.Int(60))
	case "acc":
		return strconv.Itoa(58 + g.Int(39))
	case "loss":
		return fmt.Sprintf("%.3f", 0.3+g.Float64()*1.7)
	case "gb":
		return fmt.Sprintf("%.1f", 1.2+g.Float64()*78)
	case "n":
		return strconv.Itoa(2 + g.Int(48))
	case "k":
		return strconv.Itoa(3 + g.Int(20))
	case "chunk":
		return comma(32 + g.Int(968))
	case "docs":
		return strconv.Itoa(40 + g.Int(400))
	case "lr":
		return strconv.Itoa(3 + g.Int(5))
	case "r":
		return strconv.Itoa(pickI(g.rng, []int{4, 8, 16, 32, 64}))
	case "temp":
		return strconv.Itoa(62 + g.Int(22))
	case "vram":
		return strconv.Itoa(pickI(g.rng, []int{24, 40, 80, 141, 192}))
	case "sm":
		return strconv.Itoa(pickI(g.rng, []int{80, 86, 89, 90}))
	case "vtok":
		return pick(g.rng, []string{"32k", "128k", "256k"})
	case "shard":
		return fmt.Sprintf("pod-%d/shard-%d", g.Int(8), g.Int(64))
	}
	return "{" + name + "}"
}

var slotRe = regexp.MustCompile(`\{(\w+)\}`)

func (g *Generator) render(tpl string) string {
	return slotRe.ReplaceAllStringFunc(tpl, func(m string) string {
		return g.slot(m[1 : len(m)-1])
	})
}

var infoTemplates = []string{
	"Streaming completion … {tok} tokens ({tps} tok/s)",
	"Embedding {chunk} chunks → vector store {vstore}",
	"Retrieving context top_k={k} from {vstore} · {ms} ms",
	"Reranking {chunk} candidates with {model}",
	"Tool call {tool}() → {chunk} results in {ms} ms",
	"Agent step {n}: {tool}({query})",
	"Summarizing thread … {tok} tokens in/out",
	"Guardrail pass · {n} policy checks · {ms} ms",
	"Prompt cache hit rate {pct}%",
	"KV cache reuse {pct}% · {tok} tokens saved",
	"Batching {n} requests · queue depth {k}",
	"Speculative decoding accepted {pct}% of drafts",
	"GPU {gpu} util {pct}% · VRAM {vram} GB · {temp}°C",
	"Warmup batch {n}/20 · p50 {ms} ms · p99 {ms} ms",
	"Loading tokenizer {model} · vocab {vtok}",
	"Checkpoint upload {gb} GB → s3://ml-artifacts/{model}",
	"Fine-tune epoch {n} · loss {loss} · lr 2e-{lr}",
	"Evaluating {eval} · acc {acc}%",
	"Indexing {chunk} documents → {vstore} ({docs} docs/s)",
	"Rolling out {model} to {pct}% of traffic",
	"Calibrating int8 quantization · perplexity {loss}",
	"Rebalancing {shard} · {gb} GB moved",
	"Cache warming {vstore} · {chunk} vectors",
	"Distilling {model} → student acc {acc}%",
	"Tracing {n} spans · flush in {ms} ms",
	"Compiling kernels for sm_{sm}",
	"Thinking … {tok} tokens of internal monologue",
	"Reasoning depth {n} · branch factor {k}",
	"Drafting response v{n} · {tok} tokens",
	"Evaluating {n} candidate answers · best score {pct}%",
	"Reconsidering approach · {n} steps backtracked",
	"Aligning output with system policy · {pct}% compliance",
	"Summarizing chain-of-thought → {tok} tokens",
	"Reflecting on draft · confidence {pct}%",
	"Planning tool calls · {n} steps queued",
	"Retrieving long-term memory · {chunk} vectors recalled",
	"Debating {n} hypotheses · weighting evidence",
	"Analyzing user intent · {n} interpretations",
}

var debugTemplates = []string{
	"HTTP/2 keepalive ping ok · {ms} ms",
	"GC pause {ms} ms · heap {gb} GB",
	"Span sampled trace_id=…{n}",
	"Conn pool: {n} idle · {k} in use",
	"Redis GET cache:{model} · {ms} ms",
	"Prefetch {chunk} pages from page cache",
	"Zero-copy read {gb} GB from {shard}",
	"Scheduled compaction on {vstore}",
}

var warnTemplates = []string{
	"Rate limit approaching · {pct}% of quota used",
	"Slow tool response · {tool} took {ms} ms",
	"Context window {pct}% full — trimming history",
	"High GPU temp {temp}°C — mild throttling",
	"Retry budget {pct}% consumed for {region}",
	"Queue depth {n} > threshold {k}",
}

var errorTemplates = []string{
	"Upstream 502 · failing over to {region}",
	"Embedding request failed · re-queued {chunk} chunks",
	"Token budget exceeded · truncating response",
	"Vector store timeout ({vstore}) · retrying",
	"Checkpoint write failed · rolling back {gb} GB",
}

var taskTemplates = []string{
	"Loading model weights {model}",
	"Uploading dataset {dataset}",
	"Embedding corpus → {vstore}",
	"Running eval suite {eval}",
	"Fine-tuning {model} (LoRA r={r})",
	"Indexing documents → {vstore}",
	"Warm-starting KV cache",
	"Compiling CUDA kernels",
	"Pruning attention heads",
	"Distilling {model}",
	"Benchmarking inference latency",
	"Validating checkpoints",
	"Syncing artifact registry",
	"Precompiling prompts",
	"Sharding tensors (tp={n})",
	"Rolling cache warming",
	"Thinking … step {n}",
	"Reasoning over prompt ({tok} tokens)",
	"Chain-of-thought tracing ({n}/{k})",
	"Planning tool calls ({n} steps)",
	"Reflecting on draft · confidence {pct}%",
	"Self-correcting response ({n} revisions)",
	"Analyzing user intent",
	"Retrieving long-term memory",
	"Debating {n} hypotheses",
	"Verifying answer with {tool}",
}

func (g *Generator) LogLine() (level, text string) {
	roll := g.Float64()
	switch {
	case roll < 0.05:
		return "ERROR", g.render(pick(g.rng, errorTemplates))
	case roll < 0.15:
		return "WARN", g.render(pick(g.rng, warnTemplates))
	case roll < 0.35:
		return "DEBUG", g.render(pick(g.rng, debugTemplates))
	default:
		return "INFO", g.render(pick(g.rng, infoTemplates))
	}
}

func (g *Generator) TaskName() string {
	return g.render(pick(g.rng, taskTemplates))
}

func (g *Generator) DoneLine(task string, secs float64, retries int) string {
	if retries > 0 {
		return fmt.Sprintf("%s — done in %.1fs (%d retries)", task, secs, retries)
	}
	return fmt.Sprintf("%s — done in %.1fs", task, secs)
}

func (g *Generator) RetryLine(task string, attempt, max, backoffMs int) string {
	return fmt.Sprintf("%s — transient error, retrying (%d/%d) after %d ms", task, attempt, max, backoffMs)
}

func comma(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	out := make([]byte, 0, len(s)+len(s)/3)
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}
