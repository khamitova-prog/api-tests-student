import { BasePage } from './basePage.js';

export class MainPage extends BasePage {
  constructor(page) {
    super(page);
    this.loginButton = page.getByTestId('login-button-desktop');
    this.userMenu = page.getByTestId('user-menu-button');
    this.profileLink = page.getByTestId('profile-link');
  }

  async openLogin() {
    await this.loginButton.click();
  }

  async openProfile() {
    await this.userMenu.click();
    await this.profileLink.click();
  }
}
