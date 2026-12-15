#!/usr/bin/env node
"use strict";

const { spawnSync } = require("child_process");
const path = require("path");

const PLATFORM_MAP = { win32: "windows", linux: "linux", darwin: "darwin" };
const ARCH_MAP = { x64: "amd64", arm64: "arm64" };

const os = PLATFORM_MAP[process.platform];
const arch = ARCH_MAP[process.arch];
if (!os || !arch) {
  console.error(`boil: unsupported platform ${process.platform}/${process.arch}`);
  process.exit(1);
}

const ext = os === "windows" ? ".exe" : "";
const bin = path.join(__dirname, "..", "dist", `boil_${os}_${arch}${ext}`);

const result = spawnSync(bin, process.argv.slice(2), { stdio: "inherit" });
if (result.error) {
  console.error(`boil: failed to run ${bin}: ${result.error.message}`);
  process.exit(1);
}
process.exit(result.status === null ? 1 : result.status);
