  Columns

  # List all columns
  curl http://localhost:8080/api/columns

  # Create a column
  curl -X POST http://localhost:8080/api/columns \
    -H "Content-Type: application/json" \
    -d '{"title": "To Do"}'

  Tasks

  # List all tasks
  curl http://localhost:8080/api/tasks

  # List tasks filtered by column
  curl "http://localhost:8080/api/tasks?columnId=<column_id>"

  # Create a task
  curl -X POST http://localhost:8080/api/tasks \
    -H "Content-Type: application/json" \
    -d '{"text": "My first task", "columnId": "<column_id>"}'

  # Move a task to another column
  curl -X PUT http://localhost:8080/api/tasks/<task_id>/move \
    -H "Content-Type: application/json" \
    -d '{"columnId": "<target_column_id>"}'

  End-to-end flow example:

  # 1. Create two columns
  curl -X POST http://localhost:8080/api/columns \
    -H "Content-Type: application/json" \
    -d '{"title": "To Do"}'

  curl -X POST http://localhost:8080/api/columns \
    -H "Content-Type: application/json" \
    -d '{"title": "Done"}'

  # 2. Create a task in the first column (replace <col_id> with ID from step 1)
  curl -X POST http://localhost:8080/api/tasks \
    -H "Content-Type: application/json" \
    -d '{"text": "Build something cool", "columnId": "<col_id>"}'

  # 3. Move the task to Done (replace IDs accordingly)
  curl -X PUT http://localhost:8080/api/tasks/<task_id>/move \
    -H "Content-Type: application/json" \
    -d '{"columnId": "<done_col_id>"}'

