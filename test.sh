#!/bin/bash

# Test script for LLM Battle

echo "Testing LLM Battle with debug mode enabled..."
echo ""
echo "This will run a single round with debug output to see what's happening."
echo ""

# Run with a single round and debug mode
# Pass empty context via echo
echo "" | ./llm-battle -rounds=1 -verbose -debug -model1=llama3.2 -model2=llama3.2
