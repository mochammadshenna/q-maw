#!/bin/bash

# Script to remove hardcoded model specifications from all .prompt files
# This allows the application to use multiple AI providers dynamically

echo "Updating prompt files to remove hardcoded model specifications..."

# Find all .prompt files except those in templates/ directory
find prompts/ -name "*.prompt" -not -path "prompts/templates/*" | while read -r file; do
    echo "Processing: $file"
    
    # Create a temporary file
    temp_file=$(mktemp)
    
    # Remove the model line from the YAML frontmatter
    # This regex removes the line that starts with "model:" and any following whitespace
    sed '/^model:/d' "$file" > "$temp_file"
    
    # Replace the original file with the updated content
    mv "$temp_file" "$file"
    
    echo "  ✓ Removed model specification from $file"
done

echo "✅ All prompt files updated successfully!"
echo ""
echo "The application can now use multiple AI providers dynamically:"
echo "- Google Gemini (default)"
echo "- Anthropic Claude"
echo "- OpenAI GPT"
echo ""
echo "Provider selection is based on task type:"
echo "- Reasoning/Analysis: Claude"
echo "- Code Generation: OpenAI"
echo "- Multimodal/Vision: Gemini"
echo "- Default: Google Gemini"
