# Embedding Schema Troubleshooting Guide

## Common Issues and Solutions

### **Issue 1: Vector Extension Not Found**

**Error Message:**
```
ERROR: extension "vector" does not exist
```

**Solution:**
You need to install the `pgvector` extension in your PostgreSQL database.

#### **Installation Methods:**

**Option A: Using Homebrew (macOS)**
```bash
brew install pgvector
```

**Option B: Using Docker**
```dockerfile
FROM postgres:15
RUN apt-get update && apt-get install -y postgresql-15-pgvector
```

**Option C: Manual Installation**
```bash
# Download and compile pgvector
git clone --branch v0.5.1 https://github.com/pgvector/pgvector.git
cd pgvector
make
make install
```

**Option D: Using PostgreSQL Package Manager**
```bash
# For Ubuntu/Debian
sudo apt-get install postgresql-15-pgvector

# For CentOS/RHEL
sudo yum install postgresql15-pgvector
```

#### **Enable Extension in Database:**
```sql
-- Connect to your database and run:
CREATE EXTENSION vector;
```

### **Issue 2: UUID Extension Not Found**

**Error Message:**
```
ERROR: extension "uuid-ossp" does not exist
```

**Solution:**
```sql
-- Enable uuid-ossp extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Or use the built-in gen_random_uuid() function (PostgreSQL 13+)
-- The fixed schema uses gen_random_uuid() which is available by default
```

### **Issue 3: Permission Issues**

**Error Message:**
```
ERROR: permission denied to create extension
```

**Solution:**
```sql
-- Grant necessary permissions to your user
GRANT CREATE ON DATABASE your_database_name TO your_username;

-- Or run as superuser
sudo -u postgres psql -d your_database_name
```

### **Issue 4: Vector Dimension Mismatch**

**Error Message:**
```
ERROR: vector dimension mismatch
```

**Solution:**
The vector dimensions must match the embedding model dimensions:
- Google Text Embedding V1: 768 dimensions
- Google Text Embedding V3 Small: 1536 dimensions  
- Google Text Embedding V3 Large: 3072 dimensions

### **Issue 5: Index Creation Failures**

**Error Message:**
```
ERROR: could not create index
```

**Solution:**
The fixed schema includes error handling for index creation. If indexes fail:
1. Check if you have sufficient disk space
2. Verify vector extension is properly installed
3. Check PostgreSQL version compatibility (requires PostgreSQL 11+)

## **Step-by-Step Installation Guide**

### **1. Prerequisites**
- PostgreSQL 11 or higher
- Administrative access to the database

### **2. Install pgvector Extension**

**For macOS:**
```bash
brew install pgvector
```

**For Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install postgresql-15-pgvector
```

**For CentOS/RHEL:**
```bash
sudo yum install postgresql15-pgvector
```

### **3. Connect to Your Database**
```bash
psql -h localhost -U your_username -d your_database_name
```

### **4. Enable Extensions**
```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

### **5. Run the Complete Schema**
```bash
psql -h localhost -U your_username -d your_database_name -f internal/database/schema.sql
```

### **6. Verify Installation**
```sql
-- Check if extensions are enabled
SELECT * FROM pg_extension WHERE extname IN ('vector', 'uuid-ossp');

-- Check if tables were created
SELECT table_name FROM information_schema.tables 
WHERE table_schema = 'public' 
AND table_name IN ('users', 'sessions', 'chats', 'messages', 'context_memory', 'api_keys', 
                   'embedding_models', 'hotel_embeddings', 'menu_embeddings', 'menu_items')
ORDER BY table_name;

-- Check if indexes were created
SELECT indexname FROM pg_indexes 
WHERE tablename LIKE '%embedding%';
```

## **Alternative: Simplified Schema (Without Vector Extension)**

If you can't install pgvector, here's a simplified version that stores embeddings as JSONB:

```sql
-- Simplified embedding schema without vector extension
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

-- Create regular indexes
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_hotel_id ON hotel_embeddings(hotel_id);
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_content_type ON hotel_embeddings(content_type);
CREATE INDEX IF NOT EXISTS idx_hotel_embeddings_metadata ON hotel_embeddings USING gin(metadata);
```

## **Testing the Installation**

### **1. Test Vector Extension**
```sql
-- Test vector creation
SELECT '[1,2,3]'::vector(3);

-- Test vector operations
SELECT '[1,2,3]'::vector(3) <-> '[4,5,6]'::vector(3);
```

### **2. Test Schema Creation**
```sql
-- Test table creation
INSERT INTO embedding_models (name, provider, model_name, dimensions, description) 
VALUES ('test-model', 'test', 'test-model', 768, 'Test model');

-- Test embedding insertion
INSERT INTO hotel_embeddings (hotel_id, content_type, content, embedding_768) 
VALUES ('hotel-1', 'description', 'Test hotel', '[1,2,3]'::vector(768));
```

### **3. Test Vector Similarity Search**
```sql
-- Test similarity search
SELECT hotel_id, content, embedding_768 <-> '[1,2,3]'::vector(768) as distance
FROM hotel_embeddings 
ORDER BY embedding_768 <-> '[1,2,3]'::vector(768)
LIMIT 5;
```

## **Common Commands**

### **Check Extension Status**
```sql
SELECT * FROM pg_extension WHERE extname IN ('vector', 'uuid-ossp');
```

### **List All Tables**
```sql
SELECT table_name FROM information_schema.tables WHERE table_schema = 'public';
```

### **Check Table Structure**
```sql
\d embedding_models
\d hotel_embeddings
```

### **Drop and Recreate (if needed)**
```sql
-- Drop tables (in order due to dependencies)
DROP TABLE IF EXISTS service_embeddings CASCADE;
DROP TABLE IF EXISTS destination_embeddings CASCADE;
DROP TABLE IF EXISTS guest_preference_embeddings CASCADE;
DROP TABLE IF EXISTS menu_embeddings CASCADE;
DROP TABLE IF EXISTS hotel_embeddings CASCADE;
DROP TABLE IF EXISTS embedding_models CASCADE;
```

## **Support and Resources**

- **pgvector Documentation**: https://github.com/pgvector/pgvector
- **PostgreSQL Extensions**: https://www.postgresql.org/docs/current/extend-extensions.html
- **Vector Similarity Search**: https://github.com/pgvector/pgvector#similarity-search

## **Next Steps**

After successful installation:

1. **Test the schema**: Run the verification queries above
2. **Load sample data**: Insert test embeddings to verify functionality
3. **Configure Q-MAW**: Update database configuration to use the new tables
4. **Test RAG functionality**: Verify that vector similarity search works

---

*If you continue to have issues, please check:*
1. PostgreSQL version (requires 11+)
2. Database permissions
3. Available disk space
4. Extension installation logs
