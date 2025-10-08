#!/bin/bash

# Quick Fix for Embedding Schema Issues
# This script provides multiple solutions for common embedding schema problems

set -e

echo "🔧 Q-MAW Embedding Schema Quick Fix"
echo "===================================="

# Function to check if pgvector is installed
check_pgvector() {
    if psql -d postgres -c "SELECT 1 FROM pg_extension WHERE extname = 'vector';" 2>/dev/null | grep -q "1"; then
        return 0
    else
        return 1
    fi
}

# Function to install pgvector on macOS
install_pgvector_macos() {
    echo "📦 Installing pgvector on macOS..."
    if command -v brew &> /dev/null; then
        brew install pgvector
        echo "✅ pgvector installed via Homebrew"
    else
        echo "❌ Homebrew not found. Please install pgvector manually:"
        echo "   git clone --branch v0.5.1 https://github.com/pgvector/pgvector.git"
        echo "   cd pgvector && make && make install"
        return 1
    fi
}

# Function to install pgvector on Linux
install_pgvector_linux() {
    echo "📦 Installing pgvector on Linux..."
    if command -v apt-get &> /dev/null; then
        sudo apt-get update
        sudo apt-get install -y postgresql-15-pgvector || sudo apt-get install -y postgresql-14-pgvector || sudo apt-get install -y postgresql-13-pgvector
    elif command -v yum &> /dev/null; then
        sudo yum install -y postgresql15-pgvector || sudo yum install -y postgresql14-pgvector || sudo yum install -y postgresql13-pgvector
    else
        echo "❌ Package manager not found. Please install pgvector manually."
        return 1
    fi
}

# Function to create simplified schema without vector extension
create_simplified_schema() {
    echo "📋 Creating simplified embedding schema (without vector extension)..."
    
    cat > /tmp/simplified_schema.sql << 'EOF'
-- Simplified Embedding Schema (No Vector Extension Required)
-- Uses JSONB to store embeddings instead of vector types

-- Create embedding models table
CREATE TABLE IF NOT EXISTS embedding_models (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    provider VARCHAR(50) NOT NULL,
    model_name VARCHAR(100) NOT NULL,
    dimensions INTEGER NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert supported embedding models
INSERT INTO embedding_models (name, provider, model_name, dimensions, description) VALUES 
    ('text-embedding-004', 'google', 'text-embedding-004', 768, 'Google Text Embedding V1 - 768 dimensions'),
    ('text-embedding-3-small', 'google', 'text-embedding-3-small', 1536, 'Google Text Embedding V3 Small - 1536 dimensions'),
    ('text-embedding-3-large', 'google', 'text-embedding-3-large', 3072, 'Google Text Embedding V3 Large - 3072 dimensions')
ON CONFLICT (name) DO NOTHING;

-- Hotel embeddings (simplified)
CREATE TABLE IF NOT EXISTS hotel_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hotel_id VARCHAR(100) NOT NULL,
    content_type VARCHAR(50) NOT NULL,
    content TEXT NOT NULL,
    embedding_data JSONB, -- Store embeddings as JSON array
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Menu embeddings (simplified)
CREATE TABLE IF NOT EXISTS menu_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id VARCHAR(100) NOT NULL,
    content_type VARCHAR(50) NOT NULL,
    content TEXT NOT NULL,
    embedding_data JSONB, -- Store embeddings as JSON array
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create basic indexes
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_hotel_id ON hotel_embeddings(hotel_id);
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_content_type ON hotel_embeddings(content_type);
CREATE INDEX IF NOT EXISTS idx_menu_embeddings_menu_item_id ON menu_embeddings(menu_item_id);
CREATE INDEX IF NOT EXISTS idx_menu_embeddings_content_type ON menu_embeddings(content_type);

-- Create metadata indexes
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_metadata ON hotel_embeddings USING gin(metadata);
CREATE INDEX IF NOT EXISTS idx_menu_embeddings_metadata ON menu_embeddings USING gin(metadata);

SELECT 'Simplified embedding schema created successfully!' as status;
EOF

    echo "✅ Simplified schema created at /tmp/simplified_schema.sql"
    echo "📋 To use this schema, run:"
    echo "   psql -d your_database -f /tmp/simplified_schema.sql"
}

# Main script logic
echo "🔍 Checking system..."

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install PostgreSQL first."
    exit 1
fi

echo "✅ PostgreSQL found"

# Check if pgvector is installed
if check_pgvector; then
    echo "✅ pgvector extension is already installed"
    echo "🎉 You can use the full embedding schema!"
    echo "📋 Run: psql -d your_database -f internal/database/embedding_schema_fixed.sql"
else
    echo "⚠️  pgvector extension not found"
    echo ""
    echo "🔧 Choose a solution:"
    echo "1. Install pgvector extension (recommended)"
    echo "2. Use simplified schema (no vector extension required)"
    echo ""
    read -p "Enter your choice (1 or 2): " choice
    
    case $choice in
        1)
            echo "📦 Installing pgvector extension..."
            if [[ "$OSTYPE" == "darwin"* ]]; then
                if install_pgvector_macos; then
                    echo "✅ pgvector installed successfully"
                    echo "📋 Now run: psql -d your_database -f internal/database/embedding_schema_fixed.sql"
                else
                    echo "❌ Failed to install pgvector. Falling back to simplified schema..."
                    create_simplified_schema
                fi
            elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
                if install_pgvector_linux; then
                    echo "✅ pgvector installed successfully"
                    echo "📋 Now run: psql -d your_database -f internal/database/embedding_schema_fixed.sql"
                else
                    echo "❌ Failed to install pgvector. Falling back to simplified schema..."
                    create_simplified_schema
                fi
            else
                echo "❌ Unsupported OS. Creating simplified schema..."
                create_simplified_schema
            fi
            ;;
        2)
            create_simplified_schema
            ;;
        *)
            echo "❌ Invalid choice. Creating simplified schema..."
            create_simplified_schema
            ;;
    esac
fi

echo ""
echo "🎉 Fix completed!"
echo "=================="
echo ""
echo "📚 For more information, see:"
echo "   - documents/embedding-schema-troubleshooting.md"
echo "   - documents/embedding-implementation-guide.md"
echo ""
echo "🔧 If you still have issues:"
echo "   1. Check PostgreSQL version (requires 11+)"
echo "   2. Verify database permissions"
echo "   3. Check available disk space"
echo "   4. Review the troubleshooting guide"
