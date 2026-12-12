{{- define "voltmesh.name" -}}{{ .Release.Name }}{{- end -}}
{{- define "voltmesh.labels" -}}
app.kubernetes.io/name: voltmesh
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end -}}
{{- define "voltmesh.config" -}}
- name: COOKIE_SECURE
  value: {{ or .Values.ingress.enabled .Values.config.secureCookies | quote }}
- name: ADDRESS
  value: ":8080"
- name: STATIONS
  value: {{ .Values.config.stations | quote }}
- name: SEED_DEMO
  value: {{ .Values.config.seedDemo | quote }}
- name: HISTORY
  value: {{ .Values.config.history | quote }}
- name: KAFKA_BROKERS
  value: {{ .Values.config.kafkaBrokers | quote }}
- name: REDIS_URL
  value: {{ .Values.config.redisURL | quote }}
- name: OTEL_EXPORTER_OTLP_ENDPOINT
  value: {{ .Values.config.otlpEndpoint | quote }}
- name: AUTO_CHARGING_SIMULATION
  value: {{ .Values.config.autoSimulation | quote }}
- name: SIM_URL
  value: http://{{ .Release.Name }}-simulator:8091
{{- end -}}
{{- define "voltmesh.security" -}}
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities:
  drop: ["ALL"]
{{- end -}}
