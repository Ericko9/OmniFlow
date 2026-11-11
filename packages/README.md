# OmniFlow Shared Packages (`packages/`)

Direktori ini berisi pustaka bersama (Shared Libraries) yang digunakan lintas microservice agar standar observabilitas dan kontrak data tetap konsisten:

- **`logger/`**: Pustaka structured logging berbasis `log/slog` (Go) dengan ekstraksi otomatis `request_id`, `tenant_id`, dan `service_name`.
- **`common-dto/`**: Standar amplop respons HTTP (`APIResponse`, `PaginatedResponse`, `ErrorDetail`) dan kontrak skema Event Domain (`EventEnvelope`).
- **`py-common/`**: Paket utilitas Python (`omniflow_common`) yang menyamakan format JSON log, response envelope, dan event payload pada layanan berbasis FastAPI/Worker.
