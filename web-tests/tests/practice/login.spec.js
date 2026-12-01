import { test, expect } from '../../fixtures/auth.fixture.js';
import { loadCredentials } from '../../configs/environment.js';
import { MainPage } from '../../pages/mainPage.js';
import { LoginPopupPage } from '../../pages/loginPopupPage.js';
import { ProfilePage } from '../../pages/profilePage.js';

test('Пустая форма показывает ошибки email и пароля', async ({ page }) => {
  // Arrange
  const main = new MainPage(page);
  const popup = new LoginPopupPage(page);
  await main.open();
  await main.openLogin();

  // Act
  await popup.submit();

  // Assert
  await expect(popup.emailError).toBeVisible();
  await expect(popup.emailError).toHaveText('Email обязателен');
  await expect(popup.passwordError).toBeVisible();
  await expect(popup.passwordError).toHaveText('Пароль обязателен');
});

test('Вход через API показывает email учебного аккаунта в профиле', async ({ authedPage }) => {
  // Arrange
  const main = new MainPage(authedPage);
  const profile = new ProfilePage(authedPage);
  const { email } = loadCredentials();

  // Act
  await main.openProfile();

  // Assert
  await expect(profile.email).toBeVisible();
  await expect(profile.email).toHaveText(email);
});
