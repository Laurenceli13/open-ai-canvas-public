import { expect, test } from "bun:test";

import { resourceStorageLabel, resourceStorageLocation, resourceStorageTitle } from "../src/lib/canvas/resource-storage-status";

test("public http media is presented as a remote reference", () => {
    const url = "https://ai-costume-gallery.pages.dev/img/SPR-0001.webp";
    expect(resourceStorageLocation(undefined, url)).toBe("remote");
    expect(resourceStorageLabel(undefined, url)).toBe("远程引用");
    expect(resourceStorageTitle(undefined, url)).toContain("不复制进对象存储");
});

test("resource storage keys keep uploaded and local semantics", () => {
    expect(resourceStorageLocation("resource:file-1")).toBe("oss");
    expect(resourceStorageLabel("resource:file-1")).toBe("已上传");
    expect(resourceStorageLocation("image:local-1")).toBe("local");
    expect(resourceStorageLabel("image:local-1")).toBe("本地");
    expect(resourceStorageLocation()).toBe("none");
});
