export const PROMPT_FONT_URL: string

export interface RenderedPromptImage {
  /** Base64-encoded 8-bit grayscale PNG without data: prefix */
  png: string
  /** Random multilingual generic instruction without challenge keywords */
  text: string
}

export function promptRenderer(
  fontBytes: ArrayBuffer
): (prompt: string) => Promise<RenderedPromptImage>
