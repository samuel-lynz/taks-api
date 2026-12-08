// migrations/002_create_users.js
// mongosh taskdb migrations/002_create_users.js
db.createCollection("users")
db.users.createIndex({ email: 1 }, { unique: true }) // enforces uniqueness like SQL UNIQUE
print("users collection ready") 