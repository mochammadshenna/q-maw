#!/bin/bash

# Developer Standards CLI Tool
# Provides standardized development workflows and code analysis

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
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

print_header() {
    echo -e "${BLUE}[DEV-STANDARDS]${NC} $1"
}

# Function to call Genkit flows
call_genkit_flow() {
    local flow_name="$1"
    local input_data="$2"
    
    curl -s -X POST "http://localhost:9005/$flow_name" \
        -H "Content-Type: application/json" \
        -d "$input_data"
}

# Function to check if Genkit is running
check_genkit() {
    if ! curl -s http://localhost:9005/health > /dev/null; then
        print_error "Genkit application is not running on localhost:9005"
        print_status "Please start it with: make run"
        exit 1
    fi
}

# Code review function
code_review() {
    local file_path="$1"
    local language="${2:-typescript}"
    local framework="${3:-vue}"
    
    if [[ ! -f "$file_path" ]]; then
        print_error "File $file_path does not exist"
        return 1
    fi
    
    print_header "Code Review: $file_path"
    
    local code=$(cat "$file_path")
    local input_data=$(cat <<EOF
{
    "code": $(echo "$code" | jq -R -s .),
    "language": "$language",
    "framework": "$framework",
    "standards": ["vue-standards", "typescript-standards", "general-standards"]
}
EOF
)
    
    local result=$(call_genkit_flow "code-review" "$input_data")
    echo "$result" | jq .
}

# Project structure generator
generate_structure() {
    local project_type="${1:-vue}"
    local features="${2:-routing,state-management,api-calls}"
    local requirements="${3:-Standard project with TypeScript}"
    
    print_header "Generating Project Structure: $project_type"
    
    local features_array=$(echo "$features" | tr ',' '\n' | jq -R . | jq -s .)
    local input_data=$(cat <<EOF
{
    "projectType": "$project_type",
    "features": $features_array,
    "requirements": "$requirements"
}
EOF
)
    
    local result=$(call_genkit_flow "project-structure-generator" "$input_data")
    echo "$result" | jq .
}

# Development workflow guide
dev_workflow() {
    local task="${1:-implement feature}"
    local project_type="${2:-vue}"
    local current_step="${3:-planning}"
    
    print_header "Development Workflow: $task"
    
    local input_data=$(cat <<EOF
{
    "task": "$task",
    "projectType": "$project_type",
    "currentStep": "$current_step"
}
EOF
)
    
    local result=$(call_genkit_flow "development-workflow" "$input_data")
    echo "$result" | jq .
}

# Vue project standards check
vue_standards() {
    local file_path="$1"
    local task="${2:-code review}"
    
    if [[ ! -f "$file_path" ]]; then
        print_error "File $file_path does not exist"
        return 1
    fi
    
    print_header "Vue Project Standards Check: $file_path"
    
    local code=$(cat "$file_path")
    local input_data=$(cat <<EOF
{
    "projectType": "vue",
    "task": "$task",
    "code": $(echo "$code" | jq -R -s .)
}
EOF
)
    
    local result=$(call_genkit_flow "vue-project-standards" "$input_data")
    echo "$result" | jq .
}

# Generate new command
new_command() {
    local command_name="$1"
    local description="$2"
    local steps="$3"
    local examples="$4"
    
    if [[ -z "$command_name" || -z "$description" ]]; then
        print_error "Usage: new-command <name> <description> <steps> <examples>"
        return 1
    fi
    
    print_header "Generating New Command: $command_name"
    
    local steps_array=$(echo "$steps" | tr ',' '\n' | jq -R . | jq -s .)
    local examples_array=$(echo "$examples" | tr ',' '\n' | jq -R . | jq -s .)
    local input_data=$(cat <<EOF
{
    "commandName": "$command_name",
    "description": "$description",
    "steps": $steps_array,
    "examples": $examples_array
}
EOF
)
    
    local result=$(call_genkit_flow "new-command-generator" "$input_data")
    echo "$result"
}

# Image optimization
optimize_images() {
    local image_paths="$1"
    local quality="${2:-80}"
    local formats="${3:-webp,jpg}"
    
    if [[ -z "$image_paths" ]]; then
        print_error "Usage: optimize-images <image_paths> [quality] [formats]"
        return 1
    fi
    
    print_header "Image Optimization"
    
    local paths_array=$(echo "$image_paths" | tr ',' '\n' | jq -R . | jq -s .)
    local formats_array=$(echo "$formats" | tr ',' '\n' | jq -R . | jq -s .)
    local input_data=$(cat <<EOF
{
    "imagePaths": $paths_array,
    "quality": $quality,
    "formats": $formats_array
}
EOF
)
    
    local result=$(call_genkit_flow "image-optimization" "$input_data")
    echo "$result" | jq .
}

# Testing standards
testing_standards() {
    local component="$1"
    local test_type="${2:-unit}"
    local framework="${3:-vue}"
    
    print_header "Testing Standards: $component"
    
    local input_data=$(cat <<EOF
{
    "component": "$component",
    "testType": "$test_type",
    "framework": "$framework"
}
EOF
)
    
    local result=$(call_genkit_flow "testing-standards" "$input_data")
    echo "$result" | jq .
}

# Main script logic
case "${1:-help}" in
    "code-review")
        check_genkit
        code_review "$2" "$3" "$4"
        ;;
    "structure")
        check_genkit
        generate_structure "$2" "$3" "$4"
        ;;
    "workflow")
        check_genkit
        dev_workflow "$2" "$3" "$4"
        ;;
    "vue-standards")
        check_genkit
        vue_standards "$2" "$3"
        ;;
    "new-command")
        check_genkit
        new_command "$2" "$3" "$4" "$5"
        ;;
    "optimize-images")
        check_genkit
        optimize_images "$2" "$3" "$4"
        ;;
    "testing")
        check_genkit
        testing_standards "$2" "$3" "$4"
        ;;
    "help"|*)
        echo "Developer Standards CLI Tool"
        echo ""
        echo "Usage: $0 <command> [args]"
        echo ""
        echo "Commands:"
        echo "  code-review <file> [language] [framework]     Review code against standards"
        echo "  structure [type] [features] [requirements]    Generate project structure"
        echo "  workflow [task] [type] [step]                 Get development workflow"
        echo "  vue-standards <file> [task]                   Check Vue.js standards"
        echo "  new-command <name> <desc> <steps> <examples>  Generate new command"
        echo "  optimize-images <paths> [quality] [formats]   Optimize images"
        echo "  testing <component> [type] [framework]        Get testing standards"
        echo "  help                                          Show this help"
        echo ""
        echo "Examples:"
        echo "  $0 code-review src/components/Button.vue typescript vue"
        echo "  $0 structure vue routing,state-management \"Vue app with TypeScript\""
        echo "  $0 workflow \"add feature\" vue implementation"
        echo "  $0 vue-standards src/App.vue \"component review\""
        echo "  $0 new-command \"analyze-code\" \"Analyze code for issues\" \"read,identify,suggest\" \"file1.vue,file2.ts\""
        echo "  $0 optimize-images \"img1.png,img2.jpg\" 85 \"webp,jpg\""
        echo "  $0 testing \"UserProfile\" unit vue"
        ;;
esac
