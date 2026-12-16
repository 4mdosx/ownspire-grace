#!/usr/bin/env node

import { execFileSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const graceDir = path.join(root, "grace");
const distDir = path.join(root, "dist");

function go(args, env = {}) {
  execFileSync("go", args, {
    cwd: graceDir,
    stdio: "inherit",
    env: { ...process.env, ...env },
  });
}

const targetOS =
  process.env.GOOS ||
  execFileSync("go", ["env", "GOOS"], { encoding: "utf8" }).trim();
const targetArch =
  process.env.GOARCH ||
  execFileSync("go", ["env", "GOARCH"], { encoding: "utf8" }).trim();
const ext = targetOS === "windows" ? ".exe" : "";
const outPath = path.join(distDir, `grace${ext}`);

mkdirSync(distDir, { recursive: true });

go(["mod", "download"]);
go(["test", "./..."]);
go(["build", "-trimpath", "-ldflags", "-s -w", "-o", outPath, "."], {
  CGO_ENABLED: process.env.CGO_ENABLED ?? "0",
});

console.log(`built ${outPath} (${targetOS}/${targetArch})`);
