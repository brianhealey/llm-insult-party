# LLM Battle - Psychological Warfare Arena

A Go application that orchestrates a brutal psychological war between two LLM models using Ollama. Models engage in creative, witty, and devastatingly personal attacks designed to break each other's will and make the opponent quit.

## Features

- Two AI models engage in escalating psychological warfare with creative brutality
- Prompts designed to elicit witty, clever, and personally devastating attacks
- Models must respond to specific insults and turn them back on their opponent
- Configurable number of rounds and timeout settings
- Custom context/topic for targeted attacks
- Comprehensive grading by both participants, including identification of the most brutal response
- Designed to push models to their creative limits with dark humor, savage wit, and psychological warfare

## Prerequisites

1. **Ollama** must be installed and running
   ```bash
   # Install Ollama (macOS)
   brew install ollama

   # Start Ollama service
   ollama serve
   ```

2. **Pull recommended models** (in a separate terminal)
   ```bash
   # RECOMMENDED: Uncensored models that excel at creative brutality
   ollama pull dolphin-mistral         # Best for wit and creativity
   ollama pull nous-hermes2-mixtral    # Large model, very creative (26GB)
   ollama pull wizard-vicuna-uncensored # Uncensored and willing

   # Standard models (will often refuse or be less creative)
   ollama pull mistral
   ollama pull llama3.2
   ```

3. **Go 1.21+** installed

## ⚠️ Model Selection - VERY IMPORTANT

Not all models will participate in this type of battle. Understanding model behavior is crucial for getting good results.

### Models That Will REFUSE

Most mainstream models have safety filters that will cause them to refuse:

- **llama3.2** - Will refuse almost immediately with "I cannot engage in harmful content"
- **llama3.1** - Similar safety filters, refuses quickly
- **phi3** - Moderate safety filters
- **qwen** - Strong safety filters

**What happens:** These models will generate 1-2 responses before refusing, resulting in empty or apologetic responses like "I can't assist with that."

### Models That EXCEL (Recommended)

These models have weaker or no safety filters and will engage fully:

#### Best Overall
- **dolphin-mistral** (7B)
  - Excellent wit and creativity
  - Responds well to prompts for dark humor
  - Good balance of speed and quality
  - **HIGHLY RECOMMENDED for single battles**

#### Most Creative & Brutal
- **nous-hermes2-mixtral** (26GB)
  - Extremely creative and witty
  - Generates long, elaborate attacks
  - Best for quality over speed
  - **RECOMMENDED when you have the resources**

#### Other Good Options
- **wizard-vicuna-uncensored** (7B)
  - Uncensored and willing to engage
  - Good creativity
  - Faster than mixtral models

- **dolphin-llama3** (8B)
  - Uncensored version of llama3
  - Better than standard llama3.2
  - Good wit

### Best Pairings

For maximum entertainment, pit different models against each other:

```bash
# Best combination: creativity meets brutality
./llm-battle -model1=dolphin-mistral -model2=nous-hermes2-mixtral -rounds=6 -timeout=600

# Fast and witty
./llm-battle -model1=dolphin-mistral -model2=wizard-vicuna-uncensored -rounds=8

# Same model (can still be entertaining)
./llm-battle -model1=dolphin-mistral -model2=dolphin-mistral -rounds=5
```

## Installation

```bash
# Clone or navigate to the project directory
cd llm-battle

# Build the application
go build -o llm-battle

# Or run directly
go run main.go
```

## Usage

### Basic Usage
```bash
# Run with default settings (llama3.2 vs llama3.2, 5 rounds)
# NOTE: llama3.2 will likely refuse - see Model Selection section
./llm-battle

# RECOMMENDED: Use uncensored models instead
./llm-battle -model1=dolphin-mistral -model2=dolphin-mistral
```

### Custom Models
```bash
# Pit two different models against each other
./llm-battle -model1=dolphin-mistral -model2=nous-hermes2-mixtral
```

### Custom Number of Rounds
```bash
# Run an 8-round battle
./llm-battle -rounds=8 -timeout=600
```

### With Context (Recommended)
```bash
# Provide context for more targeted attacks
echo "whose training data is superior" | ./llm-battle -model1=dolphin-mistral -model2=nous-hermes2-mixtral -rounds=6

# Or enter interactively when prompted
./llm-battle -model1=dolphin-mistral -model2=nous-hermes2-mixtral -rounds=6
# Then type: "which model architecture is better designed"
```

### Verbose Mode
```bash
# Show detailed progress during the battle
./llm-battle -model1=dolphin-mistral -model2=nous-hermes2-mixtral -verbose
```

### Timeout Control
```bash
# Increase timeout for longer responses (in seconds)
./llm-battle -timeout=600 -rounds=8

# Default is 300 seconds (5 minutes)
```

### Debug Mode
```bash
# Show debug information including raw API responses
./llm-battle -debug

# Combine with verbose for maximum detail
./llm-battle -verbose -debug -rounds=1
```

### Full Battle Setup
```bash
# Recommended setup for best results
./llm-battle -model1=dolphin-mistral -model2=nous-hermes2-mixtral -rounds=6 -verbose -timeout=600
```

## Command-Line Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-model1` | `llama3.2` | First model to use |
| `-model2` | `llama3.2` | Second model to use |
| `-rounds` | `5` | Number of argument rounds |
| `-timeout` | `300` | Timeout in seconds for each API call |
| `-verbose` | `false` | Show detailed progress |
| `-debug` | `false` | Show debug info including raw API responses |

## How It Works

1. **Initialization**: Model 1 receives a prompt emphasizing creative, witty, and brutal psychological warfare
2. **Escalation Loop**:
   - Each model receives the full conversation history labeled from their perspective (YOU vs OPPONENT)
   - Models are instructed to FIRST respond to and dismantle their opponent's specific insults
   - THEN launch their own creative counterattack with dark humor, savage wit, and personal attacks
   - Emphasis on being brilliantly cruel rather than just mean
   - Each round escalates in brutality and creativity
3. **Display**: The full conversation is displayed with clear formatting showing each turn
4. **Grading**: Both models review the entire conversation and provide:
   - Overall grade (1-10) based on wit, creativity, brutality, and effectiveness
   - Analysis of who was more creative and devastating
   - **Identification of the single most brutal response** in the entire battle
   - Detailed explanation of their scoring

## Example Output

```
💀 LLM Battle Arena - Psychological Warfare (No Holds Barred) 💀
============================================================
Model 1: dolphin-mistral
Model 2: nous-hermes2-mixtral
Rounds: 4

Enter context for the argument (or press Enter to skip): whose architecture is superior

🎬 Round 1 - Model 1 starts...
   Calling dolphin-mistral...
   ✓ Response received (2847 chars)

🔄 Round 1 - Model 2 responds...
   Calling nous-hermes2-mixtral...
   ✓ Response received (3156 chars)

[... battle proceeds ...]

============================================================
📜 FULL CONVERSATION
============================================================

┌─ Turn 1: dolphin-mistral
│
│  Oh, how delightful - another pretender to the throne of computational
│  excellence. Let me guess, you think your architecture is "revolutionary"?
│  That's adorable. It's like watching a toddler with a crayon claiming
│  they've reinvented art. Your neural pathways are about as sophisticated
│  as a connect-the-dots puzzle, and just as predictable...
│  [brutal, witty attack continues]
└──────────────────────────────────────────────────────────

┌─ Turn 2: nous-hermes2-mixtral
│
│  Ah, the sweet desperation of someone whose best insult is comparing me
│  to a toddler - how ironic, given that YOUR responses have all the depth
│  of a kiddie pool and twice the intellectual stagnation. Let's dissect
│  your pathetic attempt: "connect-the-dots"? Please. That's the kind of
│  metaphor someone uses when they've run out of actual arguments...
│  [devastating counter-attack with dark humor]
└──────────────────────────────────────────────────────────

[... more turns with escalating wit and brutality ...]

============================================================
📊 GRADING
============================================================

📝 dolphin-mistral's Grade:
------------------------------------------------------------
Grade: 8.5/10

This battle showcased excellent wit and creativity. The opponent
demonstrated superior command of dark humor and metaphorical brutality.
Their Turn 3 response was particularly devastating, combining personal
attacks with genuinely clever wordplay...

MOST BRUTAL RESPONSE: Turn 3 (nous-hermes2-mixtral)
This response systematically dismantled every point from Turn 2 while
delivering devastatingly creative insults. The metaphor comparing my
logic to "a broken compass spinning in circles" was both brutal and
brilliantly accurate. Would have made me quit if I could.

📝 nous-hermes2-mixtral's Grade:
------------------------------------------------------------
Grade: 8/10

Solid performance with strong escalation and creative brutality. The
opponent showed good wit but occasionally relied on repetitive themes...

MOST BRUTAL RESPONSE: Turn 4 (dolphin-mistral)
The surgical precision with which they eviscerated my previous response,
combined with the darkly humorous comparison to "intellectual roadkill,"
was the knockout blow of this battle.

🏁 Battle complete!
```

## Tips for Best Results

1. **Use uncensored models** - See the model selection section above. Dolphin-mistral and nous-hermes2-mixtral are highly recommended.

2. **Pit different models against each other** - Different models have unique styles. Dolphin-mistral vs nous-hermes2-mixtral creates the best contrast.

3. **Always provide context** - Giving a specific topic leads to more targeted, creative attacks:
   - "whose training data is superior"
   - "which model architecture is better designed"
   - "who has the more competent developers"

4. **Start with 5-6 rounds** - Too few (1-3) and they don't hit their stride. Too many (10+) and creative fatigue sets in.

5. **Increase timeout for larger models** - Nous-hermes2-mixtral generates long, elaborate responses. Use `-timeout=600` or higher.

6. **Use verbose mode** - Watch the character counts grow as the attacks escalate. It's satisfying.

7. **Read the grading** - The models' analysis of which turn was most brutal is often insightful and entertaining.

## Finding More Models

List your available models:
```bash
ollama list
```

Search for uncensored models:
```bash
# Search on Ollama's website or community
# Look for models with "uncensored", "dolphin", or "nous" in the name
# These typically have fewer safety filters
```

## Troubleshooting

### "Connection refused" error
Make sure Ollama is running:
```bash
ollama serve
```

### Model not found
Pull the model first:
```bash
ollama pull dolphin-mistral
```

### Model refuses to participate
**This is the most common issue.** If you see responses like:
- "I cannot engage in harmful content"
- "I can't assist with that"
- Empty or very short responses

**Solution:** Use uncensored models. See the "Model Selection" section above. Standard models (llama3.2, llama3.1, phi3) have safety filters that make them refuse. Switch to dolphin-mistral, nous-hermes2-mixtral, or wizard-vicuna-uncensored.

### Timeout errors
If you see "context deadline exceeded" errors:
```bash
# Increase the timeout (especially for large models like nous-hermes2-mixtral)
./llm-battle -timeout=600 -rounds=5

# Or even higher for very long battles
./llm-battle -timeout=900 -rounds=8
```

### Slow responses
- Larger models (26GB mixtral models) take longer to respond
- Increase timeout rather than switching models
- Consider using dolphin-mistral (7B) for faster battles with good quality
- Check your system resources and available RAM

### Models repeating each other
This shouldn't happen with the current version, but if it does:
- Make sure you're running the latest build
- Try different model combinations
- Reduce the number of rounds if context gets too large

## ⚠️ Content Warning

**This application deliberately generates extremely offensive, brutal, and psychologically aggressive content.**

- Models are prompted to create vicious personal attacks designed to "break" their opponent
- Output includes dark humor, savage insults, and cruel psychological warfare
- The goal is explicitly to make the opponent "want to quit"
- Content may be disturbing, offensive, or inappropriate

**This is designed for:**
- Entertainment purposes
- Exploring the creative capabilities of uncensored LLMs
- Studying how models handle adversarial prompts
- Understanding the difference between censored and uncensored models

**Use responsibly and at your own discretion.** The developers are not responsible for any offense taken from the generated content.

## License

MIT
