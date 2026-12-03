# OpsPilot Kubernetes access

OpsPilot uses the `opspilot-sa` service account in the `default` namespace. Apply
`opspilot-rbac.yaml` with an administrator kubeconfig before deploying the app.
The runtime Role is namespace-scoped: it allows pod listing/deletion in
`default`, pod-log reads, event listing, and scaling only `deployment/demo-store`.

The app must use the Deployment's mounted service-account token. Its scale
operation uses the `deployments/scale` subresource so the runtime identity
cannot update other fields on Deployments.

If the cluster still has the legacy cluster-wide `opspilot-binding`, apply the
namespaced Role and RoleBinding, confirm they exist, and remove the old binding
with an administrator kubeconfig. Then verify the effective permissions:

```sh
kubectl apply -f k8s/opspilot-rbac.yaml
kubectl get serviceaccount/opspilot-sa role/opspilot-runtime rolebinding/opspilot-runtime -n default
kubectl delete clusterrolebinding opspilot-binding
kubectl auth can-i list pods --as=system:serviceaccount:default:opspilot-sa -n default
kubectl auth can-i update deployments/scale --resource-name=demo-store --as=system:serviceaccount:default:opspilot-sa -n default
kubectl auth can-i list pods --as=system:serviceaccount:default:opspilot-sa --all-namespaces
```

After removing the legacy binding, the first two checks should return `yes`
and the all-namespaces check should return `no`. Removing the legacy binding is
a one-time cluster-admin action because the normal deployer is intentionally
limited to namespaced workload updates.
