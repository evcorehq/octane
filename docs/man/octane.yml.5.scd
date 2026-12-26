octane.yml(5)

# NAME

octane.yml - configuration file for the *octane*(1) conformance harness

# SYNOPSIS

*./octane.yml*, or the file that *--config* names

# DESCRIPTION

*octane.yml* holds the settings of *octane*(1) in YAML. Every setting has a
default, so the file may be missing. OCTANE ignores fields that it does not
know.

Each source overrides the ones before it:

. Built-in defaults
. *octane.yml*
. *OCTANE_\** environment variables
. Command-line flags

The address of the CSMS is not in this file. Give it with *--csms-endpoint*, or
in a connection profile with *--connection*.

# FIELDS

*storiesDir*
	Directory with the *.story* files, for a run without paths. Default:
	*scenarios*.

*cacheDir*
	Cache directory. Default: *$XDG_CACHE_HOME/octane/cache*, or
	*~/.cache/octane/cache*.

*maxParallel*
	How many stories run at the same time. Default: *1*.

*ocppVersion*
	Run only the stories of this version: *1.6*, *2.0.1*, *2.1* or *all*.
	Default: all versions.

*lockTimeout*
	How long to wait for the lock of a cache entry, such as *60s* or *5m*.
	Default: *60s*.

*insecureSkipVerify*
	*true* disables the TLS verification of the CSMS. Never use it in
	production. Default: *false*.

*failOn*
	*any* or *major*. It has no effect yet: the exit code is 1 when any story
	failed. Default: *any*.

*parameters*
	Values for the names in the *Parameters* key of the stories. The flag
	*--param* _name=value_ overrides one of them.

# CONNECTION PROFILES

A connection profile is a YAML file with the addresses of one CSMS.
*--connection* takes its path, or its name without *.yaml*. A name is looked up
in *connections/* of the working directory, then of the configuration directory
of the user, then of */etc/octane*. The other flags win over the profile.

*csmsEndpoint*
	Required. Base WebSocket URL of the CSMS, without a station id.

*csmsBasicAuthEndpoint*, *csmsTlsEndpoint*, *csmsClientCertificateEndpoint*
	Base WebSocket URLs for security profiles 1, 2 and 3.

*csmsTlsEcdsaEndpoint*, *csmsClientCertificateEcdsaEndpoint*
	The addresses where the CSMS presents its ECDSA certificate.

*csmsCaFile*
	PEM file with the CAs that the stations trust.

*controlEndpoint*
	Base URL of the control adapter, which does the operator steps.

*controlTokenEnv*, *stationPasswordEnv*
	Names of the environment variables with the token of the control adapter
	and the password of the stations. A profile never holds a secret.

# EXAMPLES

A configuration file:

```
storiesDir: scenarios/v16
ocppVersion: "1.6"
maxParallel: 1
parameters:
  connectorId: "1"
  valid_idTag: "AABBCC"
```

A connection profile, *connections/my-csms.yaml*:

```
csmsEndpoint: ws://localhost:9210
controlEndpoint: http://localhost:8100
```

# ENVIRONMENT

*OCTANE_CACHE_DIR*, *OCTANE_MAX_PARALLEL*, *OCTANE_OCPP_VERSION*, *OCTANE_LOCK_TIMEOUT*, *OCTANE_FAIL_ON*, *OCTANE_INSECURE_SKIP_VERIFY*
	Override the field with the same name.

*OCTANE_CONTROL_TOKEN*
	Bearer token of the control adapter.

*OCTANE_STATION_PASSWORD*
	Password of the stations for security profiles 1 and 2, in hexadecimal
	form.

# SEE ALSO

*octane*(1), *octane.story*(5), *octane*(7)

Full documentation: <https://evcorehq.github.io/octane/>
