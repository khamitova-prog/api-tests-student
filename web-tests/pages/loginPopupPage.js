import { BasePage } from './basePage.js';

export class LoginPopupPage extends BasePage {
  constructor(page) {
    super(page);
    const form = page.getByTestId('login-modal').getByTestId('login-form');
    this.submitButton = form.getByTestId('login-submit-button');
    this.emailError = form.getByTestId('email-error');
    this.passwordError = form.getByTestId('password-error');
  }

  async submit() {
    await this.submitButton.click();
  }
}
