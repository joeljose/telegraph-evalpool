# GPU image for the baseline and adapter training: torch with CUDA plus the adapter kit's Python needs.
# Model downloads go to the telegraph-cache volume (/cache/hf), not into the image.
FROM pytorch/pytorch:2.7.1-cuda12.6-cudnn9-runtime
RUN pip install --no-cache-dir "transformers==4.57.1" peft numpy onnx onnxruntime pyyaml safetensors accelerate
ENV HF_HOME=/cache/hf
