# Deployment

The development environment is described by `compose.yaml`. Production deployment will use separate configuration and managed secrets. The infrastructure directory contains deployment assets and a Coolify-oriented starting point. Review image versions, external access, storage, TLS, secret handling, backups, monitoring and recovery before deploying.

Do not use development credentials in production. Restrict database, queue, cache, metrics and detailed health interfaces to trusted networks. Provision persistent storage and test restoring backups. The developer foundation is not yet a production tag service. Authentication, report processing, security review and load validation are future milestones.
