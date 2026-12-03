// Mock switch. Only build-time public variables (NEXT_PUBLIC_ prefix) are
// available in the browser. Set NEXT_PUBLIC_MOCK=1 to run the whole site with
// mock data and no backend.
export const MOCK = process.env.NEXT_PUBLIC_MOCK === "1";
