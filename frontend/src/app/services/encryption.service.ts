import { Injectable } from '@angular/core';

export type EncryptionAlgorithm = 'AES256' | 'SHA256' | 'MD5';

@Injectable({
  providedIn: 'root'
})
export class EncryptionService {

  constructor() { }

  // Simple client-side encryption (for demonstration)
  // In production, use proper crypto libraries
  encryptMessage(message: string, algorithm: EncryptionAlgorithm): Promise<string> {
    return new Promise((resolve) => {
      switch (algorithm) {
        case 'AES256':
          // Simulate AES encryption
          const encrypted = btoa(message).split('').reverse().join('');
          resolve(encrypted);
          break;
        case 'SHA256':
          // Simulate SHA256 hashing
          this.sha256(message).then(hash => resolve(hash));
          break;
        case 'MD5':
          // Simulate MD5 hashing
          const md5Hash = this.simpleMD5Hash(message);
          resolve(md5Hash);
          break;
        default:
          resolve(message);
      }
    });
  }

  decryptMessage(encryptedMessage: string, algorithm: EncryptionAlgorithm): Promise<string> {
    return new Promise((resolve) => {
      switch (algorithm) {
        case 'AES256':
          // Simulate AES decryption
          const decrypted = atob(encryptedMessage.split('').reverse().join(''));
          resolve(decrypted);
          break;
        default:
          resolve('Cannot decrypt this algorithm');
      }
    });
  }

  private async sha256(message: string): Promise<string> {
    const msgBuffer = new TextEncoder().encode(message);
    const hashBuffer = await crypto.subtle.digest('SHA-256', msgBuffer);
    const hashArray = Array.from(new Uint8Array(hashBuffer));
    const hashHex = hashArray.map(b => b.toString(16).padStart(2, '0')).join('');
    return hashHex;
  }

  private simpleMD5Hash(message: string): string {
    // Simple MD5-like hash for demo purposes
    let hash = 0;
    for (let i = 0; i < message.length; i++) {
      const char = message.charCodeAt(i);
      hash = ((hash << 5) - hash) + char;
      hash = hash & hash; // Convert to 32bit integer
    }
    return Math.abs(hash).toString(16);
  }

  getAvailableAlgorithms(): EncryptionAlgorithm[] {
    return ['AES256', 'SHA256', 'MD5'];
  }
}
