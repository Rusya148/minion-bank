{{- define "minion.labels" -}}
app.kubernetes.io/part-of: minion-bank
{{- end -}}

{{- define "minion.fullname" -}}
{{ .Release.Name }}-{{ .Chart.Name }}
{{- end -}}

{{- define "minion.base.deployment" -}}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "minion.fullname" . }}
  labels:
    {{- include "minion.labels" . | nindent 4 }}
spec:
  replicas: {{ .Values.replicas | default 1 }}
  selector:
    matchLabels:
      app: {{ include "minion.fullname" . }}
  template:
    metadata:
      labels:
        app: {{ include "minion.fullname" . }}
        {{- include "minion.labels" . | nindent 8 }}
      annotations:
        {{- if .Values.vault.enabled }}
        vault.hashicorp.com/agent-inject: "true"
        vault.hashicorp.com/role: "{{ .Values.vault.role }}"
        vault.hashicorp.com/agent-inject-secret-config: "{{ .Values.vault.secretPath }}"
        vault.hashicorp.com/agent-inject-template-config: |
          {{`{{- with secret "`}}{{ .Values.vault.secretPath }}{{`" -}}`}}
          export POSTGRES_DSN={{`{{ .Data.data.`}}{{ .Values.postgres.dsnSecretKey }}{{`}}`}}
          export KAFKA_BROKERS={{`{{ .Data.data.kafka_brokers }}`}}
          export KAFKA_USERNAME={{`{{ .Data.data.kafka_username }}`}}
          export KAFKA_PASSWORD={{`{{ .Data.data.kafka_password }}`}}
          {{`{{- end }}`}}
        {{- end }}
    spec:
      securityContext:
        runAsNonRoot: true
      initContainers:
        - name: migrator
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          command: ["/bin/sh","-c"]
          args: ["set -e; . /vault/secrets/config || true; goose -dir /app/migrations postgres \"$POSTGRES_DSN\" up"]
      containers:
        - name: app
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          envFrom:
            - secretRef:
                name: ""
          ports:
            - name: http
              containerPort: {{ .Values.service.port }}
          readinessProbe:
            httpGet: { path: {{ .Values.readiness.path }}, port: http }
            initialDelaySeconds: {{ .Values.readiness.initialDelaySeconds }}
          livenessProbe:
            httpGet: { path: {{ .Values.liveness.path }}, port: http }
            initialDelaySeconds: {{ .Values.liveness.initialDelaySeconds }}
          resources:
            {{- toYaml .Values.resources | nindent 12 }}
---
apiVersion: v1
kind: Service
metadata:
  name: {{ include "minion.fullname" . }}
  labels:
    {{- include "minion.labels" . | nindent 4 }}
spec:
  selector:
    app: {{ include "minion.fullname" . }}
  ports:
    - name: http
      port: 80
      targetPort: {{ .Values.service.port }}
{{- end -}}


