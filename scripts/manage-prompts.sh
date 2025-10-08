#!/bin/bash

# Prompt Management Script for Q-MAW
# Manages Dotprompt files and validates their structure

set -e

PROMPT_DIR="prompts"
TEMPLATE_DIR="$PROMPT_DIR/templates"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to validate prompt file structure
validate_prompt() {
    local file="$1"
    local filename=$(basename "$file")
    
    print_status "Validating $filename..."
    
    # Check if file exists
    if [[ ! -f "$file" ]]; then
        print_error "File $file does not exist"
        return 1
    fi
    
    # Check if file has .prompt extension
    if [[ ! "$filename" =~ \.prompt$ ]]; then
        print_error "File $filename does not have .prompt extension"
        return 1
    fi
    
    # Check if file has YAML front matter
    if ! head -n 1 "$file" | grep -q "^---$"; then
        print_error "File $filename does not start with YAML front matter (---)"
        return 1
    fi
    
    # Check if file has closing YAML front matter
    if ! grep -q "^---$" "$file" | tail -n +2; then
        print_error "File $filename does not have closing YAML front matter (---)"
        return 1
    fi
    
    # Check for required YAML fields
    if ! grep -q "model:" "$file"; then
        print_error "File $filename missing 'model' field in YAML"
        return 1
    fi
    
    if ! grep -q "input:" "$file"; then
        print_error "File $filename missing 'input' field in YAML"
        return 1
    fi
    
    if ! grep -q "output:" "$file"; then
        print_error "File $filename missing 'output' field in YAML"
        return 1
    fi
    
    print_status "$filename is valid ✓"
    return 0
}

# Function to list all prompt files
list_prompts() {
    print_status "Listing all prompt files:"
    find "$PROMPT_DIR" -name "*.prompt" -type f | sort | while read -r file; do
        echo "  - $(basename "$file") ($(dirname "$file"))"
    done
}

# Function to validate all prompts
validate_all_prompts() {
    print_status "Validating all prompt files..."
    local errors=0
    
    find "$PROMPT_DIR" -name "*.prompt" -type f | while read -r file; do
        if ! validate_prompt "$file"; then
            errors=$((errors + 1))
        fi
    done
    
    if [[ $errors -eq 0 ]]; then
        print_status "All prompts are valid ✓"
    else
        print_error "$errors prompt(s) have validation errors"
        exit 1
    fi
}

# Function to generate prompt from template
generate_prompt() {
    local template="$1"
    local name="$2"
    local category="$3"
    
    if [[ -z "$template" || -z "$name" || -z "$category" ]]; then
        print_error "Usage: generate_prompt <template> <name> <category>"
        return 1
    fi
    
    local template_file="$TEMPLATE_DIR/$template.prompt"
    local output_dir="$PROMPT_DIR/$category"
    local output_file="$output_dir/$name.prompt"
    
    # Create category directory if it doesn't exist
    mkdir -p "$output_dir"
    
    # Check if template exists
    if [[ ! -f "$template_file" ]]; then
        print_error "Template $template_file does not exist"
        return 1
    fi
    
    # Check if output file already exists
    if [[ -f "$output_file" ]]; then
        print_warning "File $output_file already exists"
        read -p "Overwrite? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_status "Skipping generation"
            return 0
        fi
    fi
    
    # Copy template to output file
    cp "$template_file" "$output_file"
    
    print_status "Generated $output_file from template $template"
}

# Function to show prompt statistics
show_stats() {
    print_status "Prompt Statistics:"
    
    local total=$(find "$PROMPT_DIR" -name "*.prompt" -type f | wc -l)
    echo "  Total prompts: $total"
    
    echo "  By category:"
    find "$PROMPT_DIR" -name "*.prompt" -type f | sed 's|.*/\([^/]*\)/.*|\1|' | sort | uniq -c | while read -r count category; do
        echo "    $category: $count"
    done
    
    echo "  By model:"
    find "$PROMPT_DIR" -name "*.prompt" -type f -exec grep -l "model:" {} \; | xargs grep "model:" | sed 's/.*model: *//' | sort | uniq -c | while read -r count model; do
        echo "    $model: $count"
    done
}

# Main script logic
case "${1:-help}" in
    "list")
        list_prompts
        ;;
    "validate")
        validate_all_prompts
        ;;
    "generate")
        generate_prompt "$2" "$3" "$4"
        ;;
    "stats")
        show_stats
        ;;
    "help"|*)
        echo "Q-MAW Prompt Management Script"
        echo ""
        echo "Usage: $0 <command> [args]"
        echo ""
        echo "Commands:"
        echo "  list                    List all prompt files"
        echo "  validate               Validate all prompt files"
        echo "  generate <template> <name> <category>  Generate prompt from template"
        echo "  stats                  Show prompt statistics"
        echo "  help                   Show this help message"
        echo ""
        echo "Examples:"
        echo "  $0 list"
        echo "  $0 validate"
        echo "  $0 generate base my-prompt flows"
        echo "  $0 stats"
        ;;
esac
