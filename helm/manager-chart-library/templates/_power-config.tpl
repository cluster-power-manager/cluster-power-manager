{{- define "manager-chart-library.powerconfig" -}}
apiVersion: power.cluster-power-manager.github.io/v1alpha1
kind: PowerConfig
metadata:
  # PowerConfig is a cluster-wide singleton; the CRD only accepts this name.
  name: power-config
spec:
  powerNodeSelector:
    {{ .Values.powerconfig.nodeselector.label }}: "{{  .Values.powerconfig.nodeselector.value  }}"

{{- end -}}
