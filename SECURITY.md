# Security

Please do not publish a report containing an exploitable vulnerability, credentials, location data or other sensitive information. Contact the repository maintainers privately through GitHub's private vulnerability reporting feature where available. Include affected versions, reproduction steps and potential impact. Maintainers can then coordinate a fix and disclosure.

Keep secrets in local environment files or a deployment secret manager. Do not commit tokens, private keys or customer data. Avoid logging credentials, request bodies or precise locations. Use scoped credentials and restrict operational endpoints when deploying.

The planned location encryption protocol and abuse protections require review before real public location data is accepted. The current developer foundation does not provide those features.
