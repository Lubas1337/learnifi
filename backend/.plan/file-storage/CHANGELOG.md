# Changelog

## 2026-03-14

- Parts 01-07: all done
- StorageConfig added to config.go with R2 env overrides
- aws-sdk-go-v2 dependencies installed
- Domain entities: FileInfo, UploadInput/Output, PresignResult, sentinel errors
- FileStorage port interface (7 methods)
- R2 adapter: Upload, PresignUpload, PresignDownload, Delete, DeleteMany, Stat, List
- Content-type detection via mimetype magic bytes
- Application commands: UploadFile, DeleteFile, PresignURL handlers
- HTTP endpoints: POST upload, POST presign/upload, POST presign/download, DELETE
- Container wired into app/container.go and router.go
- 19 tests passing with -race (commands + handlers)
