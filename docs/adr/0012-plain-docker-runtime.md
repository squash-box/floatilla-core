# Plain Docker is the default sandbox runtime

The launcher's runtime interface defaults to plain Docker, for compatibility with local machines. gVisor (`runsc`) is optional where the host supports it, and Kubernetes or Firecracker can be added later behind the same interface. Isolation comes mostly from provisioning (ADR-0007), plus network isolation where the sidecar is the only way out.
