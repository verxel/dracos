import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "DRACOS",
  version: packageJson.version,
  copyright: `© ${currentYear}, DRACOS.`,
  meta: {
    title: "DRACOS — Autonomous Penetration Testing Console",
    description: "LLM-driven autonomous penetration testing system console",
  },
};
