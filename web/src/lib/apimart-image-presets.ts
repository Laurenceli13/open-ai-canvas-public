import presets from "../../../backend/internal/app/image_model_presets.json";
import type { ImageCapabilityConfig } from "./model-capabilities";
import type { ModelProtocol } from "./model-protocols";

type ImageModelPreset = {
    provider: string;
    models: string[];
    image: ImageCapabilityConfig;
};

const imageModelPresets = presets as ImageModelPreset[];

export function officialImageCapabilityPreset(protocol?: ModelProtocol, model = "") {
    const normalizedProtocol = protocol?.trim();
    const normalizedModel = model.trim().replace(/^models\//, "");
    if (!normalizedProtocol || !normalizedModel) return undefined;
    const preset = imageModelPresets.find((entry) => entry.provider === normalizedProtocol && entry.models.includes(normalizedModel));
    return preset ? structuredClone(preset.image) : undefined;
}
