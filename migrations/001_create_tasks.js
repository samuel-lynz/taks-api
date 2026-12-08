// migrations/001_create_tasks.js
// Run with: mongosh taskdb migrations/001_create_tasks.js
db.createCollection("tasks")
db.tasks.createIndex({ createdAt: 1 })
print("tasks collection ready")  