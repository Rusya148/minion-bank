{{- define "minion.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion }}
app.kubernetes.io/part-of: minion-bank
{{- end -}}

{{- define "minion.fullname" -}}
{{ .Release.Name }}-{{ .Chart.Name }}
{{- end -}}

{{- define "minion.vault.annotations" -}}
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
{{- end -}}

{{- define "minion.deployment" -}}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "minion.fullname" . }}
  labels:
    {{- include "minion.labels" . | nindent 4 }}
  annotations:
    {{- include "minion.vault.annotations" . | nindent 4 }}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{ include "minion.fullname" . }}
  template:
    metadata:
      labels:
        app: {{ include "minion.fullname" . }}
        {{- include "minion.labels" . | nindent 8 }}
      annotations:
        {{- include "minion.vault.annotations" . | nindent 8 }}
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
      initContainers:
        - name: migrator
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          env:
            - name: GOOSE_DRIVER
              value: "postgres"
            - name: GOOSE_DBSTRING
              {{- if .Values.secretsRef.name }}
              valueFrom:
                secretKeyRef:
                  name: "{{ .Values.secretsRef.name }}"
                  key: POSTGRES_DSN
              {{- else }}
              value: "{{ .Values.postgres.dsn | default "" }}"
              {{- end }}
          command: ["/usr/local/bin/goose"]
          args: ["-dir","/app/migrations","up"]
      containers:
        - name: app
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          env:
            - name: HTTP_PORT
              value: "{{ .Values.env.HTTP_PORT }}"
            - name: TOPIC_APPLICATIONS_CREATED
              value: "{{ .Values.env.TOPIC_APPLICATIONS_CREATED }}"
            - name: KAFKA_BROKERS
              {{- if .Values.secretsRef.name }}
              valueFrom:
                secretKeyRef:
                  name: "{{ .Values.secretsRef.name }}"
                  key: KAFKA_BROKERS
              {{- else }}
              value: "{{ .Values.kafka.brokers }}"
              {{- end }}
            - name: KAFKA_USERNAME
              value: "{{ .Values.kafka.username }}"
            - name: KAFKA_PASSWORD
              value: "{{ .Values.kafka.password }}"
            - name: KAFKA_CLIENT_ID
              value: "{{ .Values.kafka.clientId }}"
            - name: POSTGRES_DSN
              {{- if .Values.secretsRef.name }}
              valueFrom:
                secretKeyRef:
                  name: "{{ .Values.secretsRef.name }}"
                  key: POSTGRES_DSN
              {{- else }}
              value: "{{ .Values.postgres.dsn | default "" }}"
              {{- end }}
          ports:
            - name: http
              containerPort: {{ .Values.service.port }}
          readinessProbe:
            httpGet:
              path: {{ .Values.readiness.path }}
              port: http
            initialDelaySeconds: {{ .Values.readiness.initialDelaySeconds }}
            periodSeconds: {{ .Values.readiness.periodSeconds }}
          livenessProbe:
            httpGet:
              path: {{ .Values.liveness.path }}
              port: http
            initialDelaySeconds: {{ .Values.liveness.initialDelaySeconds }}
            periodSeconds: {{ .Values.liveness.periodSeconds }}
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


