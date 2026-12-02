# cryptocli

cryptocli is a command line tool to manage, control and access Entrust Cryptographic APIs Vault. 

The Cryptographic APIs Vault provides centralized mechanism to create and manage cryptographic keys and utilize those keys to encrypt, decrypt, tokenize, detokenize, sign, verify, wrap and unwrap data. 

cryptocli v1.3, the latest release and the source in this repo, requires Entrust Cryptographic Security Platform (CSP) Vault (formerly KeyControl) version 10.6.1 or later. For an older CSP Vault, download an earlier release from the Releases section; since v1.1, each release's notes state the minimum version it requires.

A Cryptographic APIs Vault must be created by the KeyControl Security Administrator. 

Both Cryptographic APIs Vault Users and Administrators can access secrets using the cryptocli with the API Login URL. 

Access to certain commands can be restricted using tokenization permissions from access policies.

## Releases

cryptocli for Linux, for each release can be found in Releases section (https://github.com/EntrustCorporation/cryptocli/releases)

## Build instructions

The code in this repo corresponds to the latest released version of cryptocli. In general, to use cryptocli, head over to Releases section to get pre-compiled binaries. If you do plan to build, follow instructions below.
1. Install Go. Building cryptocli v1.3 needed Go 1.26 or later at the time of release. cryptocli/Makefile expects to find go at /usr/local/go/bin/go
2. cd to cryptocli/
3. To build Linux cli binary,
   
   ```$ gmake all```
5. To clean workspace,

   ```$ gmake clean```

For more information, see the "Cryptographic Security Vault for Cryptographic APIs" chapter in the Key Management Systems documentation at https://trustedcare.entrust.com/.
