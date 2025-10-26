## Done

- Refactored the subscription and rate-limiting models to be more dynamic.
- Updated the in-memory database to use the new models.
- Updated the use cases to use the new models.
- Created new JSON files for the in-memory database.
- Removed the old JSON files.

## To Do

- Implement a more robust database solution (e.g., PostgreSQL, MySQL).
- Add concurrency support to the database.
- Externalize configuration (e.g., Firebase service account key).
- Add unit and integration tests.
- Complete the subscription feature.