import { useEffect, useState } from "react";
import './assets/term.css'
import styled from "styled-components";

type Format = "human" | "ci" | "json" | "sarif" | "junit"

const FormatNames: Record<Format, string> = {
    "human": "CLI",
    "ci": "CI",
    "json": "JSON",
    "sarif": "SARIF",
    "junit": "JUnit",
}

// Types for the WebAssembly module
declare global {
    interface Window {
        handleScore: (input: string, type: Format) => string;
    }
}


const DEFAULT_INPUT = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: inference-api
  namespace: my-ai-corp
spec:
  template:
    metadata:
      labels:
        app: inference-api
    spec:
      containers:
      - name: inference-api
        image: ghcr.io/my-ai-corp/inference-api:1.4.2
---
apiVersion: policy/v1beta1
kind: PodDisruptionBudget
metadata:
  name: inference-api-pdb
  namespace: my-ai-corp
spec:
  minAvailable: 2
  selector:
    matchLabels:
      app: inference-service`

// DEFAULT_INPUT with all kube-score checks fixed
const FIXED_INPUT = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: inference-api
  namespace: my-ai-corp
spec:
  replicas: 3
  selector:
    matchLabels:
      app: inference-api
  template:
    metadata:
      labels:
        app: inference-api
    spec:
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchLabels:
                  app: inference-api
              topologyKey: kubernetes.io/hostname
      containers:
      - name: inference-api
        image: ghcr.io/my-ai-corp/inference-api:1.4.2
        imagePullPolicy: Always
        resources:
          requests:
            cpu: 100m
            memory: 128Mi
            ephemeral-storage: 1Gi
          limits:
            cpu: 200m
            memory: 128Mi
            ephemeral-storage: 1Gi
        securityContext:
          runAsNonRoot: true
          runAsUser: 10001
          runAsGroup: 10001
          readOnlyRootFilesystem: true
          allowPrivilegeEscalation: false
---
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: inference-api-pdb
  namespace: my-ai-corp
spec:
  minAvailable: 2
  selector:
    matchLabels:
      app: inference-api
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: inference-api-network-policy
  namespace: my-ai-corp
spec:
  podSelector:
    matchLabels:
      app: inference-api
  policyTypes:
  - Ingress
  - Egress`

function Run() {
    const [input, setInput] = useState(DEFAULT_INPUT)


    const [wasmLoading, setWasmLoading] = useState(false)
    const [result, setResult] = useState("")
    const [format, setFormat] = useState<Format>("human")

    const scoreWhenReady = () => {
        if (typeof window.handleScore === "undefined") {
            setWasmLoading(true)
            setTimeout(scoreWhenReady, 100);
            return;
        }

        score();
    }

    const score = () => {
        setWasmLoading(false)
        setResult("Running...")
        setResult(window.handleScore(input, format));
    }

    useEffect(() => {
        scoreWhenReady()
    }, [input, format])

    const output = wasmLoading ? "LOADING_WASM" :
        !input ? "NO_INPUT" :
            result ? "RESULT" : "RUNNING" as const

    return (
        <RunContainer>
            <div style={{color: "#4e4e4e", fontSize: 12}}>Output format</div>
                <div style={{ display: "flex", gap: 2, alignItems: "center" }}>
                    {Object.entries(FormatNames).map(([f, name]) => <OutputFormatButton $selected={format == f} key={f} onClick={() => setFormat(f as Format)}>{name}</OutputFormatButton>)}
                    {input === DEFAULT_INPUT && <ImplementFixesButton onClick={() => setInput(FIXED_INPUT)}>Implement fixes</ImplementFixesButton>}
                    {input === FIXED_INPUT && <RestoreButton onClick={() => setInput(DEFAULT_INPUT)}>Restore to original</RestoreButton>}
                </div>


        <InputOutputContainer>
            <InputTextarea value={input} onChange={(e) => setInput(e.target.value)}></InputTextarea>

            <div style={{ flex: 1, flexShrink: 0, overflow: "hidden", display: "flex", gap: 4, flexDirection: "column", minHeight: 0 }}>

                <TermContainer>
                    {output === "LOADING_WASM" && <div>Loading WebAssembly...</div>}
                    {output === "NO_INPUT" && <div>Paste your Kubernetes YAML in the textarea to get started</div>}
                    {output === "RESULT" && <>
                        {format === "human" ? <div dangerouslySetInnerHTML={{ __html: result }}></div> : <div>{result}</div>}
                    </>}
                    {output === "RUNNING" && <div>Running...</div>}
                </TermContainer></div>
        </InputOutputContainer>
        </RunContainer>
    );
}

const RunContainer = styled.div`
    @media (min-width: 1024px) {
        flex: 1 1 0;
        min-height: 0;
        display: flex;
        flex-direction: column;
    }
`

const InputOutputContainer = styled.div`
    display: flex;
    gap: 8px;
    margin-top: 16px;

    flex-direction: column;

    @media (min-width: 1024px) {
        flex-direction: row;
        flex: 1 1 0;
        min-height: 0;
  }
`

const OutputFormatButton = styled.button<{ $selected: boolean; }>`
    background: ${props => props.$selected ? "#c172a9" : "#474747"};
    color: ${props => props.$selected ? "white" : "white"};
    border-radius: 4px;
    padding: 6px 10px;
    border: 0;
    outline-offset: 2px;
    cursor: pointer;
    font-size: 14px;
`

const ImplementFixesButton = styled.button`
    background: #c172a9;
    color: white;
    border-radius: 4px;
    padding: 6px 10px;
    border: 0;
    outline-offset: 2px;
    cursor: pointer;
    font-size: 14px;
    margin-left: auto;
`

const RestoreButton = styled(ImplementFixesButton)`
    background: #474747;
`

const TermContainer = styled.div`
    background: #171717;
    border-radius: 5px;
    color: white;
    word-break: break-word;
    overflow-wrap: break-word;
    font-family: "SFMono-Regular", Monaco, Menlo, Consolas, "Liberation Mono", Courier, monospace;
    font-size: 14px;
    line-height: 20px;
    padding: 14px 18px;
    white-space: pre-wrap;
    flex: 1;
    min-height: 0;
    overflow: auto;
`

const InputTextarea = styled.textarea`
    border-radius: 5px;
    font-family: "SFMono-Regular", Monaco, Menlo, Consolas, "Liberation Mono", Courier, monospace;
    font-size: 14px;
    line-height: 20px;
    padding: 14px 18px;
    flex: 1;
    flex-shrink: 0;
    min-height: 200px;

    @media (min-width: 1024px) {
        min-height: 100px;
    }
`

export default Run;