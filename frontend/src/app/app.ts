import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { ToastsComponent } from './shared/toasts';
import { DialogComponent } from './shared/dialog';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, ToastsComponent, DialogComponent],
  template: `<router-outlet /><app-toasts /><app-dialog />`,
})
export class App {}
