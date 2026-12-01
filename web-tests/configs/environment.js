import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const envFile = fileURLToPath(new URL('../.env', import.meta.url));
if (existsSync(envFile)) process.loadEnvFile(envFile);

export const baseURL = process.env.BASE_URL || 'https://testboard.avito.com';

export function loadCredentials() {
  const { E2E_USER_EMAIL: email, E2E_USER_PASSWORD: password } = process.env;
  if (!email || !password) {
    throw new Error('Для теста профиля задайте E2E_USER_EMAIL и E2E_USER_PASSWORD в web-tests/.env или окружении');
  }
  return { email, password };
}
