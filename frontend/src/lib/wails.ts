/**
 * Wails runtime availability checker
 * This helps handle cases where the app is accessed via direct Vite dev server
 * instead of through Wails dev server
 */

export function isWailsAvailable(): boolean {
  if (typeof window === 'undefined') return false;
  
  // Check if window.go and window.runtime are available
  return (
    typeof (window as any).go !== 'undefined' &&
    typeof (window as any).runtime !== 'undefined'
  );
}

export function getWailsStatusMessage(): string {
  if (!isWailsAvailable()) {
    return '请通过 Wails 开发服务器访问应用:\nhttp://localhost:34115\n\n当前您可能正在通过 Vite 服务器 (localhost:5173) 访问,该方式无法调用后端功能。';
  }
  return '';
}

/**
 * Safely call a Wails binding function with fallback
 */
export async function safeWailsCall<T>(
  fn: () => Promise<T>,
  fallback?: T,
  errorMessage?: string
): Promise<T> {
  if (!isWailsAvailable()) {
    const msg = errorMessage || getWailsStatusMessage();
    throw new Error(msg);
  }
  
  try {
    return await fn();
  } catch (error) {
    if (fallback !== undefined) {
      console.warn('Wails call failed, using fallback:', error);
      return fallback;
    }
    throw error;
  }
}

/**
 * Check and warn about Wails availability
 * Call this on app startup to inform users
 */
export function checkWailsEnvironment(): void {
  if (!isWailsAvailable()) {
    console.warn('⚠️ Wails 运行时不可用');
    console.warn('请访问: http://localhost:34115');
    console.warn('当前 URL:', window.location.href);
  } else {
    console.log('✓ Wails 运行时已加载');
  }
}
