/**
 * Helper function to get the correct image URL
 * Handles both local storage URLs and Supabase URLs
 */
export function getImageUrl(url: string | null | undefined): string {
  if (!url) return '';
  
  // Trim whitespace and remove any extra spaces
  const cleanUrl = url.trim().replace(/\s+/g, '');
  
  // If it's already a full URL (http/https), return as is
  if (cleanUrl.startsWith('http://') || cleanUrl.startsWith('https://')) {
    console.log('Supabase URL detected:', cleanUrl);
    return cleanUrl;
  }
  
  // For local storage URLs, prepend the server URL
  // Using the base URL from environment or fallback to localhost
  const serverUrl = process.env.REACT_APP_API_URL?.replace('/api/v1', '') || 'http://localhost:8080';
  
  // Remove leading slash to avoid double slash
  const path = cleanUrl.startsWith('/') ? cleanUrl : `/${cleanUrl}`;
  
  const fullUrl = `${serverUrl}${path}`;
  console.log('Local URL converted:', { original: url, clean: cleanUrl, full: fullUrl });
  
  return fullUrl;
}