# Recorded requests of an EV

These files hold the certificate requests of ISO 15118 in EXI, the binary form
that an EV sends. A story sends them as `exiRequest`:

| File | Message | Name in a story |
| --- | --- | --- |
| `iso15118-2-installation-request.exi` | CertificateInstallationReq, ISO 15118-2 | `"<iso15118-2-installation-request>"` |
| `iso15118-2-update-request.exi` | CertificateUpdateReq, ISO 15118-2 | `"<iso15118-2-update-request>"` |
| `iso15118-20-installation-request.exi` | CertificateInstallationReq, ISO 15118-20 | `"<iso15118-20-installation-request>"` |

Each message is valid for its XML schema. EXIficient encoded it, with the
schema and the default options, as ISO 15118 asks. The schemas belong to ISO and
are not in this repository.

The certificates in the messages are test data, and their private keys are
deleted. The two messages of ISO 15118-2 have no signature. The spec of OCPP lets
the CSMS forward the request, so the contract certificate pool checks the
signature, not the CSMS.
