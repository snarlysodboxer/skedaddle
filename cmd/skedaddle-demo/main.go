package main

import (
	"fmt"
	"os"

	"github.com/snarlysodboxer/skedaddle"
)

func main() {
	oldText := `---
apiVersion: apps/v1
kind: Deployment
metadata:
  labels:
    app.kubernetes.io/component: exporter
    app.kubernetes.io/name: kube-state-metrics
    app.kubernetes.io/version: 2.18.0
  name: kube-state-metrics
  namespace: kube-system
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: kube-state-metrics
  template:
    metadata:
      labels:
        app.kubernetes.io/component: exporter
        app.kubernetes.io/name: kube-state-metrics
        app.kubernetes.io/version: 2.18.0
    spec:
      automountServiceAccountToken: true
      containers:
      - image: registry.k8s.io/kube-state-metrics/kube-state-metrics:v2.18.0
        livenessProbe:
          httpGet:
            path: /livez
            port: http-metrics
          initialDelaySeconds: 5
          timeoutSeconds: 5
        name: kube-state-metrics
        ports:
        - containerPort: 8080
          name: http-metrics
        - containerPort: 8081
          name: telemetry
        readinessProbe:
          httpGet:
            path: /readyz
            port: telemetry
          initialDelaySeconds: 5
          timeoutSeconds: 5
        securityContext:
          allowPrivilegeEscalation: false
          capabilities:
            drop:
            - ALL
          readOnlyRootFilesystem: true
          runAsNonRoot: true
          runAsUser: 65534
          seccompProfile:
            type: RuntimeDefault
      nodeSelector:
        kubernetes.io/os: linux
      serviceAccountName: kube-state-metrics`

	newText := `---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: kube-state-metrics
  namespace: kube-system
  labels:
    app.kubernetes.io/name: kube-state-metrics
    app.kubernetes.io/component: exporter
    app.kubernetes.io/version: 2.18.0
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: kube-state-metrics
  template:
    metadata:
      labels:
        app.kubernetes.io/name: kube-state-metrics
        app.kubernetes.io/component: exporter
        app.kubernetes.io/version: 2.18.0
    spec:
      serviceAccountName: kube-state-metrics
      automountServiceAccountToken: true
      containers:
      - name: kube-state-metrics
        image: registry.k8s.io/kube-state-metrics/kube-state-metrics:v2.18.0
        imagePullPolicy: TODO
        ports:
        - name: http-metrics
          containerPort: 8080
        - name: telemetry
          containerPort: 8081
        livenessProbe:
          initialDelaySeconds: 5
          timeoutSeconds: 5
          httpGet:
            port: http-metrics
            path: /livez
        readinessProbe:
          initialDelaySeconds: 5
          timeoutSeconds: 5
          httpGet:
            port: telemetry
            path: /readyz
        securityContext:
          allowPrivilegeEscalation: false
          capabilities:
            drop:
            - ALL
          readOnlyRootFilesystem: true
          runAsNonRoot: true
          runAsUser: 65534
          seccompProfile:
            type: RuntimeDefault
      nodeSelector:
        kubernetes.io/os: linux`

	// Moves derived from comparing before/after:
	// metadata: name(9->5), namespace(10->6) moved before labels(5-8 -> 7-10)
	// metadata.labels: app.kubernetes.io/name(7->8) and app.kubernetes.io/component(6->9) swapped
	// spec.template.spec: serviceAccountName(56->23) moved before automountServiceAccountToken
	// container: name(32->26) moved before image(25->27)
	// container: ports(33-37 -> 29-33) moved before livenessProbe
	// livenessProbe: initialDelaySeconds/timeoutSeconds moved before httpGet
	// livenessProbe.httpGet: port before path
	// readinessProbe: same reordering
	// ports entries: name before containerPort

	moves := []skedaddle.Move{
		// metadata: name+namespace moved before labels
		{FromStart: 9, FromEnd: 10, ToStart: 5, ToEnd: 6},
		{FromStart: 5, FromEnd: 8, ToStart: 7, ToEnd: 10},

		// spec.template.spec: serviceAccountName moved up
		{FromStart: 56, FromEnd: 56, ToStart: 23, ToEnd: 23},

		// container: name moved before image
		{FromStart: 32, FromEnd: 32, ToStart: 26, ToEnd: 26},

		// container: ports block moved before livenessProbe
		{FromStart: 33, FromEnd: 37, ToStart: 29, ToEnd: 33},
		{FromStart: 26, FromEnd: 31, ToStart: 34, ToEnd: 40},
	}

	outputPath := "demo-output.png"
	if len(os.Args) > 1 {
		outputPath = os.Args[1]
	}

	f, err := os.Create(outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	err = skedaddle.RenderToImage(oldText, newText, moves, f,
		skedaddle.WithCollapseUnchanged(true),
		skedaddle.WithContextLines(3),
		skedaddle.WithFontSize(14),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error rendering: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Wrote %s\n", outputPath)
}
