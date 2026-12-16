#!/usr/bin/env bash
# Skapar/uppdaterar Kubernetes-secretet med Calibre-Web-inloggningen som
# Learn-API:t använder för att hämta böcker från books.simonbrundin.com.
#
# Uppgifterna läses från 1Password-posten "Calibre". Kör om scriptet när
# lösenordet ändrats eller när dev-klustret skapats om.
set -euo pipefail

namespace="${NAMESPACE:-repo-template}"
context="${KUBECTL_CONTEXT:-kind-dev}"

username="$(op read 'op://Private/Calibre/username')"
password="$(op read 'op://Private/Calibre/password')"

kubectl --context "$context" -n "$namespace" create secret generic calibre-web-credentials \
  --from-literal=username="$username" \
  --from-literal=password="$password" \
  --dry-run=client -o yaml |
  kubectl --context "$context" apply -f -

echo "Secret calibre-web-credentials uppdaterat i $namespace ($context)."
