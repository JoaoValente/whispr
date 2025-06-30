import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { ApiService } from '../../services/api.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './login.component.html',
  styleUrl: './login.component.css'
})
export class LoginComponent {
  isLoginMode = true;
  showPassword = false;
  isLoading = false;
  errorMessage = '';
  authForm: FormGroup;

  constructor(
    private fb: FormBuilder,
    private apiService: ApiService,
    private router: Router
  ) {
    this.authForm = this.fb.group({
      username: ['', [Validators.required]],
      email: ['', [Validators.email]],
      password: ['', [Validators.required, Validators.minLength(6)]]
    });

    // Add email validation when in register mode
    this.updateValidation();
  }

  updateValidation() {
    if (!this.isLoginMode) {
      this.authForm.get('email')?.setValidators([Validators.required, Validators.email]);
    } else {
      this.authForm.get('email')?.clearValidators();
    }
    this.authForm.get('email')?.updateValueAndValidity();
  }

  onSubmit() {
    if (this.authForm.valid) {
      this.isLoading = true;
      this.errorMessage = '';

      const { username, email, password } = this.authForm.value;

      const authObservable = this.isLoginMode 
        ? this.apiService.login(username, password)
        : this.apiService.register(username, email, password);

      authObservable.subscribe({
        next: (response) => {
          this.isLoading = false;
          this.router.navigate(['/chat']);
        },
        error: (error) => {
          this.isLoading = false;
          this.errorMessage = error.error?.message || 'Authentication failed. Please try again.';
        }
      });
    }
  }
}
