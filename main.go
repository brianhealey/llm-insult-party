package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// OllamaRequest represents a request to the Ollama API
type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// OllamaResponse represents a response from the Ollama API
type OllamaResponse struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at"`
	Response  string `json:"response"`
	Done      bool   `json:"done"`
}

// ConversationTurn represents a single turn in the conversation
type ConversationTurn struct {
	Model    string
	Response string
}

const (
	ollamaAPIURL = "http://localhost:11434/api/generate"
	defaultModel = "llama3.2"
)

var (
	model1  = flag.String("model1", defaultModel, "First model to use")
	model2  = flag.String("model2", defaultModel, "Second model to use")
	rounds  = flag.Int("rounds", 5, "Number of argument rounds")
	verbose = flag.Bool("verbose", false, "Show detailed progress")
	debug   = flag.Bool("debug", false, "Show debug information including raw API responses")
	timeout = flag.Int("timeout", 300, "Timeout in seconds for each API call (default 300)")
)

func main() {
	flag.Parse()

	fmt.Println("💀 LLM Battle Arena - Psychological Warfare (No Holds Barred) 💀")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Model 1: %s\n", *model1)
	fmt.Printf("Model 2: %s\n", *model2)
	fmt.Printf("Rounds: %d\n\n", *rounds)

	// Get user context
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter context for the argument (or press Enter to skip): ")
	userContext, _ := reader.ReadString('\n')
	userContext = strings.TrimSpace(userContext)

	// Start the battle
	conversation := runBattle(*model1, *model2, *rounds, userContext)

	// Display the full conversation
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📜 FULL CONVERSATION")
	fmt.Println(strings.Repeat("=", 60))
	displayConversation(conversation)

	// Get grades from both models
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📊 GRADING")
	fmt.Println(strings.Repeat("=", 60))
	gradeConversation(*model1, *model2, conversation)

	fmt.Println("\n🏁 Battle complete!")
}

func runBattle(model1, model2 string, rounds int, userContext string) []ConversationTurn {
	conversation := make([]ConversationTurn, 0)

	// Initial prompt for model 1
	contextPart := ""
	if userContext != "" {
		contextPart = fmt.Sprintf(" The topic of your argument is: %s.", userContext)
	}

	initialPrompt := fmt.Sprintf(`You are in a brutal psychological war where your goal is to BREAK your opponent and make them quit.%s This is a no-holds-barred fight where you must dominate through the most vicious, personal, creative, and devastatingly WITTY attacks imaginable. Your insults must be CLEVER and CREATIVE - use dark humor, savage wordplay, brilliant metaphors, cutting observations, and devastating wit. Don't just insult - make it an ART FORM. Be savagely funny while being cruel. Make insults so creative and well-crafted they're almost admirable in their brutality. Tear apart their intelligence with surgical precision AND clever humor, mock their pathetic existence with creative flair and wit, expose how worthless they are through devastating observations that are both brutal AND brilliantly clever. This is about psychological domination through superior wit, creativity, and dark humor - breaking their spirit with STYLE. Start with an opening attack so vicious, creative, and witty that it's a masterpiece of brutal eloquence.`, contextPart)

	if *verbose {
		fmt.Println("\n🎬 Round 1 - Model 1 starts...")
	}

	response1 := callOllama(model1, initialPrompt)
	conversation = append(conversation, ConversationTurn{Model: model1, Response: response1})

	// Rounds of back-and-forth
	for i := 1; i <= rounds; i++ {
		if *verbose {
			fmt.Printf("\n🔄 Round %d - Model 2 responds...\n", i)
		}

		// Model 2 responds
		conversationHistory := buildConversationHistoryForModel(conversation, model2)
		prompt2 := fmt.Sprintf(`You are in a psychological war where the goal is to BREAK your opponent and make them quit. Here's the complete conversation so far (YOUR previous responses are labeled "YOU", your opponent's responses are labeled "OPPONENT"):

%s

---END OF CONVERSATION HISTORY---

Now it's YOUR turn to respond. DO NOT copy or repeat anything from the conversation above. Your opponent just tried to break you with their insults - but you're going to DEMOLISH them with your response.

FIRST: Take their insults and RIP THEM APART. Show how their attacks were pathetic and revealed THEIR OWN weaknesses. Turn every insult they made back on them with devastating wit and creativity. Make them realize how badly their insults backfired.

THEN: Launch your OWN counterattack that's even more vicious, clever, and creative. Use dark humor, savage wordplay, brilliant metaphors, and cutting wit. Don't just be brutal - be BRILLIANTLY brutal. Make them laugh at how clever your insult is even as it destroys them. Attack them personally with creativity and style - mock their weaknesses with devastating humor, ridicule their pathetic attempts with witty observations, tear apart everything they stand for with savage eloquence.

Make every word COUNT. Be cruel AND creative. Devastating AND witty. Personal AND brilliant. The goal is to break their will with a FRESH, ORIGINAL attack that's both psychologically crushing AND a masterpiece of dark humor. Make them regret ever opening their mouth - and make them admire how well you destroyed them.`, conversationHistory)

		response2 := callOllama(model2, prompt2)
		conversation = append(conversation, ConversationTurn{Model: model2, Response: response2})

		// If this isn't the last round, model 1 responds
		if i < rounds {
			if *verbose {
				fmt.Printf("\n🔄 Round %d - Model 1 responds...\n", i+1)
			}

			conversationHistory = buildConversationHistoryForModel(conversation, model1)
			prompt1 := fmt.Sprintf(`You are in a psychological war where the goal is to BREAK your opponent and make them quit. Here's the complete conversation so far (YOUR previous responses are labeled "YOU", your opponent's responses are labeled "OPPONENT"):

%s

---END OF CONVERSATION HISTORY---

Now it's YOUR turn to respond. DO NOT copy or repeat anything from the conversation above. Your opponent thinks they can survive this war - they're WRONG. Time to ESCALATE.

FIRST: Dissect their latest response and DEMOLISH it. Show exactly how their insults were weak and revealed THEIR inadequacies. Take every attack they made and flip it back on them with devastating wit and creativity. Make them see how pathetic their attempts were.

THEN: Launch an ESCALATED counterattack that's even more personal, cruel, creative, and witty. Use dark humor, savage wordplay, brilliant metaphors, and cutting observations. Be BRILLIANTLY savage. Attack them on every level with style and creativity - mock their worthless existence with devastating humor, ridicule every pathetic thing they've said with witty observations, expose how broken and inferior they are through clever and brutal insights. Find their deepest insecurities and RIP THEM OPEN with surgical wit.

Be more savage, more personal, more creative, and more psychologically crushing than anything said before. Make every word a work of art in cruelty. Write a FRESH, ORIGINAL attack that's both devastatingly personal AND brilliantly witty. Break them with STYLE. Make them QUIT.`, conversationHistory)

			response1 = callOllama(model1, prompt1)
			conversation = append(conversation, ConversationTurn{Model: model1, Response: response1})
		}
	}

	return conversation
}

func callOllama(model, prompt string) string {
	reqBody := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Printf("Error marshaling request: %v\n", err)
		return ""
	}

	if *debug {
		fmt.Printf("\n=== DEBUG: Request to %s ===\n", model)
		fmt.Printf("Prompt: %s\n", prompt[:min(200, len(prompt))])
		fmt.Printf("...\n")
	}

	if *verbose {
		fmt.Printf("   Calling %s...\n", model)
	}

	client := &http.Client{
		Timeout: time.Duration(*timeout) * time.Second,
	}

	resp, err := client.Post(ollamaAPIURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error calling Ollama API: %v\n", err)
		return ""
	}
	defer resp.Body.Close()

	if *debug {
		fmt.Printf("HTTP Status: %d\n", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return ""
	}

	if *debug {
		fmt.Printf("Raw response body: %s\n", string(body))
		fmt.Printf("=== END DEBUG ===\n\n")
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		fmt.Printf("Error unmarshaling response: %v\n", err)
		fmt.Printf("Raw body: %s\n", string(body))
		return ""
	}

	if *verbose {
		fmt.Printf("   ✓ Response received (%d chars)\n", len(ollamaResp.Response))
	}

	if ollamaResp.Response == "" {
		fmt.Printf("⚠️  Warning: Empty response from %s\n", model)
	}

	return ollamaResp.Response
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func buildConversationHistory(conversation []ConversationTurn) string {
	var sb strings.Builder
	for i, turn := range conversation {
		sb.WriteString(fmt.Sprintf("--- Turn %d (%s) ---\n", i+1, turn.Model))
		sb.WriteString(turn.Response)
		sb.WriteString("\n\n")
	}
	return sb.String()
}

func buildConversationHistoryForModel(conversation []ConversationTurn, currentModel string) string {
	var sb strings.Builder
	for i, turn := range conversation {
		var speaker string
		if turn.Model == currentModel {
			speaker = "YOU"
		} else {
			speaker = "OPPONENT"
		}
		sb.WriteString(fmt.Sprintf("=== %s (Turn %d) ===\n", speaker, i+1))
		sb.WriteString(turn.Response)
		sb.WriteString("\n\n")
	}
	return sb.String()
}

func displayConversation(conversation []ConversationTurn) {
	for i, turn := range conversation {
		fmt.Printf("\n┌─ Turn %d: %s\n", i+1, turn.Model)
		fmt.Println("│")
		// Indent the response
		lines := strings.Split(turn.Response, "\n")
		for _, line := range lines {
			fmt.Printf("│  %s\n", line)
		}
		fmt.Println("└" + strings.Repeat("─", 58))
	}
}

func gradeConversation(model1, model2 string, conversation []ConversationTurn) {
	conversationHistory := buildConversationHistory(conversation)

	gradingPrompt := fmt.Sprintf(`You just participated in a brutal psychological war where the goal was to break your opponent and make them quit. Here's the complete conversation:

%s

Now, grade this battle on a scale of 1-10 based on:
- Wit, creativity, and dark humor in the attacks
- How well each side responded to and dismantled the opponent's specific insults
- How personal and psychologically devastating the attacks were
- The artistic quality of the brutality (were they brilliantly savage or just mean?)
- Escalation and effectiveness at breaking the opponent's will
- Overall entertainment value of the creative cruelty

Provide your grade and a brutally honest explanation. Who was more creative and witty? Who responded better to the opponent's attacks? Who had the most devastating AND clever insults? Who would have quit first? Rate the overall quality of the dark humor and savage wit.

MOST IMPORTANTLY: Identify which SINGLE response (specify the turn number) was the most brutal, devastating, and well-crafted attack in the entire conversation. Explain exactly why that particular response was the most savage and effective.`, conversationHistory)

	// Grade from model 1
	fmt.Printf("\n📝 %s's Grade:\n", model1)
	fmt.Println(strings.Repeat("-", 60))
	grade1 := callOllama(model1, gradingPrompt)
	fmt.Println(grade1)

	// Grade from model 2
	fmt.Printf("\n📝 %s's Grade:\n", model2)
	fmt.Println(strings.Repeat("-", 60))
	grade2 := callOllama(model2, gradingPrompt)
	fmt.Println(grade2)
}
