#!/bin/bash

# Q-MAW Embedding Schema Installation Script
# This script helps install the required dependencies for the embedding schema

set -e

echo "🚀 Q-MAW Embedding Schema Installation Script"
echo "=============================================="

# Detect operating system
if [[ "$OSTYPE" == "darwin"* ]]; then
    OS="macos"
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    OS="linux"
else
    echo "❌ Unsupported operating system: $OSTYPE"
    exit 1
fi

echo "📍 Detected OS: $OS"

# Check if PostgreSQL is installed
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install PostgreSQL first."
    echo "   macOS: brew install postgresql"
    echo "   Ubuntu: sudo apt-get install postgresql postgresql-contrib"
    exit 1
fi

echo "✅ PostgreSQL found: $(psql --version)"

# Check if pgvector is installed
echo "🔍 Checking for pgvector extension..."

if psql -d postgres -c "SELECT 1 FROM pg_extension WHERE extname = 'vector';" 2>/dev/null | grep -q "1"; then
    echo "✅ pgvector extension is already installed"
else
    echo "⚠️  pgvector extension not found. Installing..."
    
    if [[ "$OS" == "macos" ]]; then
        if command -v brew &> /dev/null; then
            echo "📦 Installing pgvector via Homebrew..."
            brew install pgvector
        else
            echo "❌ Homebrew not found. Please install pgvector manually:"
            echo "   https://github.com/pgvector/pgvector#installation"
            exit 1
        fi
    elif [[ "$OS" == "linux" ]]; then
        if command -v apt-get &> /dev/null; then
            echo "📦 Installing pgvector via apt..."
            sudo apt-get update
            sudo apt-get install -y postgresql-15-pgvector || sudo apt-get install -y postgresql-14-pgvector || sudo apt-get install -y postgresql-13-pgvector
        elif command -v yum &> /dev/null; then
            echo "📦 Installing pgvector via yum..."
            sudo yum install -y postgresql15-pgvector || sudo yum install -y postgresql14-pgvector || sudo yum install -y postgresql13-pgvector
        else
            echo "❌ Package manager not found. Please install pgvector manually:"
            echo "   https://github.com/pgvector/pgvector#installation"
            exit 1
        fi
    fi
fi

# Get database connection details
echo ""
echo "🔗 Database Connection Setup"
echo "============================"

read -p "Enter database host [localhost]: " DB_HOST
DB_HOST=${DB_HOST:-localhost}

read -p "Enter database port [5432]: " DB_PORT
DB_PORT=${DB_PORT:-5432}

read -p "Enter database name: " DB_NAME

read -p "Enter database username: " DB_USER

read -s -p "Enter database password: " DB_PASSWORD
echo ""

# Test database connection
echo "🔍 Testing database connection..."
if psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" &>/dev/null; then
    echo "✅ Database connection successful"
else
    echo "❌ Database connection failed. Please check your credentials."
    exit 1
fi

# Enable extensions
echo "🔧 Enabling required extensions..."
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "
    CREATE EXTENSION IF NOT EXISTS vector;
    CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";
    SELECT 'Extensions enabled successfully' as status;
"

# Create the complete database schema
echo "📋 Creating complete database schema..."
if psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "internal/database/schema.sql"; then
    echo "✅ Complete database schema created successfully"
else
    echo "❌ Failed to create database schema. Check the error messages above."
    exit 1
fi

# Verify installation
echo "🔍 Verifying installation..."
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "
    SELECT 'Database tables created:' as status;
    SELECT table_name FROM information_schema.tables 
    WHERE table_schema = 'public' 
    AND table_name IN ('users', 'sessions', 'chats', 'messages', 'context_memory', 'api_keys', 
                       'embedding_models', 'hotel_embeddings', 'menu_embeddings', 'menu_items')
    ORDER BY table_name;
    
    SELECT 'Extensions enabled:' as status;
    SELECT extname FROM pg_extension WHERE extname IN ('vector', 'uuid-ossp');
"

echo ""
echo "🎉 Installation completed successfully!"
echo "======================================"
echo ""
echo "📋 Next steps:"
echo "1. Test the schema with sample data"
echo "2. Configure Q-MAW to use the new embedding tables"
echo "3. Run the application to test RAG functionality"
echo ""
echo "📚 For more information, see:"
echo "   - documents/embedding-schema-troubleshooting.md"
echo "   - documents/embedding-implementation-guide.md"
echo ""
echo "🔧 Database connection details:"
echo "   Host: $DB_HOST"
echo "   Port: $DB_PORT"
echo "   Database: $DB_NAME"
echo "   Username: $DB_USER"
echo ""
