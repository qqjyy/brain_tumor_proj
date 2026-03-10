from flask import Flask, request, jsonify
import torch
import base64, io, os
import numpy as np
import nibabel as nib
from PIL import Image
from torchvision import transforms
from unet import UNet
import cv2
from flask_cors import CORS 

app = Flask(__name__)
CORS(app)

# 加载模型
model = UNet()
model.load_state_dict(torch.load("model.pth", map_location="cpu"))
model.eval()

def preprocess_nii(nii_path):
    """处理 NIfTI 并返回原始切片的 numpy 数组和 PIL 对象"""
    img = nib.load(nii_path)
    data = img.get_fdata()
    
    depth = data.shape[2]
    slice_idx = depth // 2
    img_slice = data[:, :, slice_idx]
    
    # 归一化到 0-255
    img_min, img_max = img_slice.min(), img_slice.max()
    if img_max > img_min:
        img_slice = (img_slice - img_min) / (img_max - img_min) * 255
    img_slice = img_slice.astype(np.uint8)
    
    # 返回 numpy 版(用于叠加)和 PIL 版(用于 Tensor 转换)
    return img_slice, Image.fromarray(img_slice).convert("L")

def create_overlay(original_slice, mask_slice):
    """将原始切片与掩码图叠加生成红色区域图"""
    # 1. 统一尺寸：将原始切片缩放到模型输出的 256x256
    original_resized = cv2.resize(original_slice, (256, 256))
    original_rgb = cv2.cvtColor(original_resized, cv2.COLOR_GRAY2RGB)

    # 2. 处理 mask：二值化并转为 uint8
    mask_np = (mask_slice > 0.5).astype(np.uint8) * 255
    
    # 3. 创建红色层
    red_mask = np.zeros_like(original_rgb)
    red_mask[mask_np > 0] = [255, 0, 0] 

    # 4. 叠加 (原图 0.7 + 红色层 0.3)
    overlay = cv2.addWeighted(original_rgb, 0.7, red_mask, 0.3, 0)
    
    # 5. 转 Base64
    is_success, buffer = cv2.imencode(".png", cv2.cvtColor(overlay, cv2.COLOR_RGB2BGR))
    return base64.b64encode(buffer).decode('utf-8')

@app.route("/predict", methods=["POST"])
def predict():
    if 'image' not in request.files:
        return jsonify({"error": "未上传文件"}), 400
        
    img_file = request.files["image"]
    temp_path = "temp_process.nii"
    img_file.save(temp_path)
    
    try:
        # 1. 预处理
        orig_np, pil_img = preprocess_nii(temp_path)
        
        # 2. 转换为 Tensor
        tf = transforms.Compose([
            transforms.Resize((256, 256)),
            transforms.ToTensor()
        ])
        img_tensor = tf(pil_img).unsqueeze(0)
        
        # 3. 推理
        with torch.no_grad():
            output = model(img_tensor)
            # 假设输出经过 sigmoid，取第一个通道
            mask = torch.sigmoid(output)[0][0].cpu().numpy()
            
        # 4. 计算定量指标
        ratio = (mask > 0.5).mean() * 100
        
        # 5. 生成可视化叠加图 (这是给导师看的重点)
        overlay_base64 = create_overlay(orig_np, mask)
        
        return jsonify({
            "mask": overlay_base64, # 现在的 mask 字段返回的是红色的对比图
            "analysis": {"tumor_ratio": f"{ratio:.2f}%"}
        })
        
    except Exception as e:
        import traceback
        traceback.print_exc()
        return jsonify({"error": str(e)}), 500
    finally:
        if os.path.exists(temp_path):
            os.remove(temp_path)

if __name__ == "__main__":
    app.run(port=5000, debug=True)