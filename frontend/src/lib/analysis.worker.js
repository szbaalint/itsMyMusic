import { analyzeAudio } from "./audioAnalysis.js";

self.onmessage = ({ data }) => self.postMessage(analyzeAudio(data));
