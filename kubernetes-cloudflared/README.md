# Cloudflare Tunnel

Cloudflare: [Dashboard](https://dash.cloudflare.com/dd1a431d1dc8a74c5a2083262e2668b2/home)

Cloudflare tunnel initiates outbound connections to Cloudflare Edge and reuse that connection for sending/receiving data. Since no inbound connections to the cloudflared pods are required for normal tunnel operation, a Kubernetes Service is not required.

