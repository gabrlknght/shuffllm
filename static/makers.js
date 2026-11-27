// ── Model makers ──
// Who made a model, recognised from its name (qwen3:8b → Qwen), so cards can
// show the maker's logo and Stats can break the deck down by maker. A card can
// name its maker itself (edit sheet), or say it has none.
// Logos: static/makers, from LobeHub Icons (MIT), except Thinking Machines (its own
// wordmark, which LobeHub doesn't have yet); trademarks of their owners.
// Order matters: the first match wins, so fine-tune families come before the
// base models they're built on (Hermes before Llama, DeepSeek's distills
// before Qwen and Llama).
(function () {
  const MAKERS = [
    { id: 'hermes', name: 'Nous Research', logo: 'nousresearch', re: /hermes|nous-|nousresearch/ },
    { id: 'deepseek', name: 'DeepSeek', logo: 'deepseek', re: /deepseek/ },
    { id: 'qwen', name: 'Qwen', logo: 'qwen', re: /qwen|qwq|qwopus/ },
    { id: 'gemma', name: 'Gemma', logo: 'gemma', re: /gemma/ },
    { id: 'meta', name: 'Meta Llama', logo: 'meta', re: /(^|[^a-z])(code)?llama(?!\.cpp)|llama-?\d/ },
    { id: 'mistral', name: 'Mistral AI', logo: 'mistral', re: /mistral|mixtral|codestral|devstral|magistral|ministral|pixtral|voxtral|mathstral/ },
    { id: 'liquid', name: 'Liquid AI', logo: 'liquid', re: /(^|[^a-z])lfm|liquid/ },
    { id: 'microsoft', name: 'Microsoft Phi', logo: 'microsoft', re: /(^|[^a-z])phi-?\d|(^|[^a-z])phi([^a-z]|$)|orca/ },
    { id: 'ibm', name: 'IBM Granite', logo: 'ibm', re: /granite/ },
    { id: 'zhipu', name: 'Z.ai GLM', logo: 'zhipu', re: /(^|[^a-z])glm|chatglm|codegeex/ },
    { id: 'kimi', name: 'Moonshot Kimi', logo: 'kimi', re: /kimi|moonlight/ },
    { id: 'nvidia', name: 'NVIDIA Nemotron', logo: 'nvidia', re: /nemotron|nvidia/ },
    { id: 'cohere', name: 'Cohere', logo: 'cohere', re: /command-?r|command-?a|(^|[^a-z])aya|c4ai|cohere/ },
    { id: 'ai2', name: 'Ai2 OLMo', logo: 'ai2', re: /olmo|tulu|molmo/ },
    { id: 'minimax', name: 'MiniMax', logo: 'minimax', re: /minimax/ },
    { id: 'huggingface', name: 'Hugging Face', logo: 'huggingface', re: /smollm|smolvlm|zephyr/ },
    { id: 'yi', name: '01.AI Yi', logo: 'yi', re: /(^|[^a-z])yi[-:_ ]/ },
    { id: 'internlm', name: 'InternLM', logo: 'internlm', re: /internlm|internvl/ },
    { id: 'hunyuan', name: 'Tencent Hunyuan', logo: 'hunyuan', re: /hunyuan/ },
    { id: 'baidu', name: 'Baidu ERNIE', logo: 'baidu', re: /ernie/ },
    { id: 'bytedance', name: 'ByteDance Seed', logo: 'bytedance', re: /seed-?(oss|coder)|bytedance|doubao/ },
    { id: 'stepfun', name: 'StepFun', logo: 'stepfun', re: /stepfun|(^|[^a-z])step-?\d/ },
    { id: 'tii', name: 'TII Falcon', logo: 'tii', re: /falcon/ },
    { id: 'xai', name: 'xAI Grok', logo: 'xai', re: /grok/ },
    { id: 'thinkingmachines', name: 'Thinking Machines', logo: 'thinkingmachines', re: /inkling/ },
    // Frontier labs last, so a local fine-tune that names them (Qwen3-…-Claude-Opus-Distill,
    // …-GPT-5-Distill) still goes to the base model's maker. gpt4all isn't OpenAI.
    { id: 'openai', name: 'OpenAI', logo: 'openai', re: /gpt-?oss|chatgpt|openai|(^|[^a-z])gpt-\d/ },
    { id: 'anthropic', name: 'Anthropic Claude', logo: 'claude', re: /claude|anthropic/ },
    { id: 'gemini', name: 'Google Gemini', logo: 'gemini', re: /gemini/ },
  ];
  const byId = Object.fromEntries(MAKERS.map(m => [m.id, m]));

  // The part of a name that says what the model is: hf.co/unsloth/Qwen3-8B-GGUF → qwen3-8b-gguf
  const modelPart = name => String(name || '').toLowerCase().split('/').pop();

  function detectMaker(name) {
    const s = modelPart(name);
    const hit = MAKERS.find(m => m.re.test(s));
    return hit ? hit.id : '';
  }

  // The maker to show for a card: its own choice, else the one its name suggests.
  function makerOf(card) {
    if (!card) return null;
    if (card.maker === 'none') return null;
    if (card.maker && byId[card.maker]) return byId[card.maker];
    const id = detectMaker(card.name);
    return id ? byId[id] : null;
  }

  const logoURL = mk => `makers/${mk.logo}.svg`;
  // The logo is the card's art unless the card asks for its emoji.
  const showsLogo = card => !!makerOf(card) && card.art !== 'emoji';

  window.makers = { list: MAKERS, byId, detectMaker, makerOf, logoURL, showsLogo };
})();
