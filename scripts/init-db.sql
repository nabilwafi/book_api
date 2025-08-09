-- Database Initialization Script
-- This script sets up the initial database structure and configuration

-- Create extensions if they don't exist
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Create custom types
DO $$ BEGIN
    CREATE TYPE user_role AS ENUM ('admin', 'user', 'moderator');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE book_status AS ENUM ('available', 'borrowed', 'reserved', 'maintenance');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role user_role DEFAULT 'user',
    is_active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP WITH TIME ZONE,
    profile_data JSONB DEFAULT '{}',
    
    -- Constraints
    CONSTRAINT users_username_length CHECK (length(username) >= 3),
    CONSTRAINT users_email_format CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

-- Create books table
CREATE TABLE IF NOT EXISTS books (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    author VARCHAR(255) NOT NULL,
    isbn VARCHAR(20) UNIQUE,
    description TEXT,
    status book_status DEFAULT 'available',
    publication_year INTEGER,
    genre VARCHAR(100),
    language VARCHAR(50) DEFAULT 'English',
    pages INTEGER,
    publisher VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    metadata JSONB DEFAULT '{}',
    
    -- Constraints
    CONSTRAINT books_title_length CHECK (length(title) >= 1),
    CONSTRAINT books_author_length CHECK (length(author) >= 1),
    CONSTRAINT books_publication_year_range CHECK (publication_year > 1000 AND publication_year <= EXTRACT(YEAR FROM CURRENT_DATE) + 10),
    CONSTRAINT books_pages_positive CHECK (pages > 0)
);

-- Create borrowings table (for future use)
CREATE TABLE IF NOT EXISTS borrowings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    borrowed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    returned_at TIMESTAMP WITH TIME ZONE,
    is_returned BOOLEAN DEFAULT false,
    fine_amount DECIMAL(10,2) DEFAULT 0.00,
    notes TEXT,
    
    -- Constraints
    CONSTRAINT borrowings_due_date_future CHECK (due_date > borrowed_at),
    CONSTRAINT borrowings_returned_logic CHECK (
        (is_returned = true AND returned_at IS NOT NULL) OR 
        (is_returned = false AND returned_at IS NULL)
    )
);

-- Create audit log table
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    table_name VARCHAR(50) NOT NULL,
    record_id UUID NOT NULL,
    action VARCHAR(20) NOT NULL, -- INSERT, UPDATE, DELETE
    old_values JSONB,
    new_values JSONB,
    changed_by UUID REFERENCES users(id),
    changed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    ip_address INET,
    user_agent TEXT
);

-- Create sessions table (for JWT blacklist and session management)
CREATE TABLE IF NOT EXISTS user_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    ip_address INET,
    user_agent TEXT,
    is_active BOOLEAN DEFAULT true,
    
    -- Constraints
    CONSTRAINT sessions_expires_future CHECK (expires_at > created_at)
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_active ON users(is_active);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);

CREATE INDEX IF NOT EXISTS idx_books_title ON books(title);
CREATE INDEX IF NOT EXISTS idx_books_author ON books(author);
CREATE INDEX IF NOT EXISTS idx_books_isbn ON books(isbn);
CREATE INDEX IF NOT EXISTS idx_books_status ON books(status);
CREATE INDEX IF NOT EXISTS idx_books_genre ON books(genre);
CREATE INDEX IF NOT EXISTS idx_books_created_at ON books(created_at);

CREATE INDEX IF NOT EXISTS idx_borrowings_user_id ON borrowings(user_id);
CREATE INDEX IF NOT EXISTS idx_borrowings_book_id ON borrowings(book_id);
CREATE INDEX IF NOT EXISTS idx_borrowings_due_date ON borrowings(due_date);
CREATE INDEX IF NOT EXISTS idx_borrowings_returned ON borrowings(is_returned);
CREATE INDEX IF NOT EXISTS idx_borrowings_borrowed_at ON borrowings(borrowed_at);

CREATE INDEX IF NOT EXISTS idx_audit_logs_table_record ON audit_logs(table_name, record_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_changed_at ON audit_logs(changed_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_changed_by ON audit_logs(changed_by);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_token_hash ON user_sessions(token_hash);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_sessions_active ON user_sessions(is_active);

-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for updated_at
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_books_updated_at ON books;
CREATE TRIGGER update_books_updated_at
    BEFORE UPDATE ON books
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create audit trigger function
CREATE OR REPLACE FUNCTION audit_trigger_function()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO audit_logs (table_name, record_id, action, old_values, changed_at)
        VALUES (TG_TABLE_NAME, OLD.id, TG_OP, row_to_json(OLD), CURRENT_TIMESTAMP);
        RETURN OLD;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_logs (table_name, record_id, action, old_values, new_values, changed_at)
        VALUES (TG_TABLE_NAME, NEW.id, TG_OP, row_to_json(OLD), row_to_json(NEW), CURRENT_TIMESTAMP);
        RETURN NEW;
    ELSIF TG_OP = 'INSERT' THEN
        INSERT INTO audit_logs (table_name, record_id, action, new_values, changed_at)
        VALUES (TG_TABLE_NAME, NEW.id, TG_OP, row_to_json(NEW), CURRENT_TIMESTAMP);
        RETURN NEW;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Create audit triggers
DROP TRIGGER IF EXISTS audit_users_trigger ON users;
CREATE TRIGGER audit_users_trigger
    AFTER INSERT OR UPDATE OR DELETE ON users
    FOR EACH ROW
    EXECUTE FUNCTION audit_trigger_function();

DROP TRIGGER IF EXISTS audit_books_trigger ON books;
CREATE TRIGGER audit_books_trigger
    AFTER INSERT OR UPDATE OR DELETE ON books
    FOR EACH ROW
    EXECUTE FUNCTION audit_trigger_function();

-- Create function to clean up expired sessions
CREATE OR REPLACE FUNCTION cleanup_expired_sessions()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM user_sessions WHERE expires_at < CURRENT_TIMESTAMP;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Create function to get user statistics
CREATE OR REPLACE FUNCTION get_user_stats(user_uuid UUID)
RETURNS TABLE(
    total_borrowed INTEGER,
    currently_borrowed INTEGER,
    overdue_books INTEGER,
    total_fine DECIMAL(10,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*)::INTEGER as total_borrowed,
        COUNT(CASE WHEN is_returned = false THEN 1 END)::INTEGER as currently_borrowed,
        COUNT(CASE WHEN is_returned = false AND due_date < CURRENT_TIMESTAMP THEN 1 END)::INTEGER as overdue_books,
        COALESCE(SUM(fine_amount), 0)::DECIMAL(10,2) as total_fine
    FROM borrowings 
    WHERE user_id = user_uuid;
END;
$$ LANGUAGE plpgsql;

-- Insert default admin user (password: admin123)
-- Note: In production, this should be changed immediately
INSERT INTO users (id, username, email, password_hash, role, email_verified)
VALUES (
    uuid_generate_v4(),
    'admin',
    'admin@example.com',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', -- password: admin123
    'admin',
    true
) ON CONFLICT (email) DO NOTHING;

-- Insert sample books for testing
INSERT INTO books (title, author, isbn, description, publication_year, genre, pages, publisher) VALUES
('The Go Programming Language', 'Alan Donovan, Brian Kernighan', '978-0134190440', 'The authoritative resource to writing clear and idiomatic Go', 2015, 'Technology', 380, 'Addison-Wesley Professional'),
('Clean Code', 'Robert C. Martin', '978-0132350884', 'A Handbook of Agile Software Craftsmanship', 2008, 'Technology', 464, 'Prentice Hall'),
('Design Patterns', 'Gang of Four', '978-0201633610', 'Elements of Reusable Object-Oriented Software', 1994, 'Technology', 395, 'Addison-Wesley Professional'),
('The Pragmatic Programmer', 'David Thomas, Andrew Hunt', '978-0135957059', 'Your Journey to Mastery', 2019, 'Technology', 352, 'Addison-Wesley Professional'),
('Microservices Patterns', 'Chris Richardson', '978-1617294549', 'With examples in Java', 2018, 'Technology', 520, 'Manning Publications')
ON CONFLICT (isbn) DO NOTHING;

-- Create a view for active borrowings
CREATE OR REPLACE VIEW active_borrowings AS
SELECT 
    b.id,
    b.user_id,
    u.username,
    u.email,
    b.book_id,
    bk.title as book_title,
    bk.author as book_author,
    b.borrowed_at,
    b.due_date,
    CASE 
        WHEN b.due_date < CURRENT_TIMESTAMP THEN true 
        ELSE false 
    END as is_overdue,
    CURRENT_TIMESTAMP - b.due_date as overdue_duration,
    b.fine_amount
FROM borrowings b
JOIN users u ON b.user_id = u.id
JOIN books bk ON b.book_id = bk.id
WHERE b.is_returned = false;

-- Create a view for book availability
CREATE OR REPLACE VIEW book_availability AS
SELECT 
    b.id,
    b.title,
    b.author,
    b.isbn,
    b.status,
    CASE 
        WHEN b.status = 'available' THEN true
        ELSE false
    END as is_available,
    COUNT(br.id) as total_borrowings,
    COUNT(CASE WHEN br.is_returned = false THEN 1 END) as current_borrowings
FROM books b
LEFT JOIN borrowings br ON b.id = br.book_id
GROUP BY b.id, b.title, b.author, b.isbn, b.status;

-- Grant permissions (adjust as needed for your setup)
-- GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO your_app_user;
-- GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO your_app_user;
-- GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO your_app_user;

-- Create maintenance procedures
CREATE OR REPLACE FUNCTION maintenance_cleanup()
RETURNS TABLE(
    expired_sessions_deleted INTEGER,
    old_audit_logs_deleted INTEGER
) AS $$
DECLARE
    sessions_deleted INTEGER;
    audit_deleted INTEGER;
BEGIN
    -- Clean up expired sessions
    SELECT cleanup_expired_sessions() INTO sessions_deleted;
    
    -- Clean up old audit logs (older than 1 year)
    DELETE FROM audit_logs WHERE changed_at < CURRENT_TIMESTAMP - INTERVAL '1 year';
    GET DIAGNOSTICS audit_deleted = ROW_COUNT;
    
    RETURN QUERY SELECT sessions_deleted, audit_deleted;
END;
$$ LANGUAGE plpgsql;

-- Log successful initialization
DO $$
BEGIN
    RAISE NOTICE 'Database initialization completed successfully at %', CURRENT_TIMESTAMP;
END
$$;