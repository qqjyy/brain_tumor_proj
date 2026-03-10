import torch
from unet import UNet

model = UNet()

torch.save(model.state_dict(),"model.pth")

print("model.pth 已生成")