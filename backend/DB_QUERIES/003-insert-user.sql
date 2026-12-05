INSERT INTO users (
 username,
 email,
 password,
 is_admin
 ) VALUES (
    'Steve', 
    'steve@example.com', 
    'password123', 
    false
    )
RETURNING id;