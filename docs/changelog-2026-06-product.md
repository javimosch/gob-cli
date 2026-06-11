
        <div class="feature-card rounded-xl p-6">
          <div class="flex items-start gap-4">
            <div class="w-12 h-12 rounded-lg bg-emerald-500/10 flex items-center justify-center flex-shrink-0">
              <span class="text-2xl">🗄️</span>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-white mb-2">Scheduled File Backups</h3>
              <p class="text-slate-400 leading-relaxed">Automatically backs up files from remote servers (or local paths) on an hourly schedule. Uses rsync over SSH to pull files, computes SHA256 to detect changes, and stores only unique versions.</p>
            </div>
          </div>
        </div>

        <div class="feature-card rounded-xl p-6">
          <div class="flex items-start gap-4">
            <div class="w-12 h-12 rounded-lg bg-blue-500/10 flex items-center justify-center flex-shrink-0">
              <span class="text-2xl">🔒</span>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-white mb-2">Encrypted Archives</h3>
              <p class="text-slate-400 leading-relaxed">Each backup version is stored as a password-protected zip archive. Supports per-backup passwords, a global master password via CLI flag or env var, and PKWARE encryption.</p>
            </div>
          </div>
        </div>

        <div class="feature-card rounded-xl p-6">
          <div class="flex items-start gap-4">
            <div class="w-12 h-12 rounded-lg bg-purple-500/10 flex items-center justify-center flex-shrink-0">
              <span class="text-2xl">🧹</span>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-white mb-2">Smart Retention</h3>
              <p class="text-slate-400 leading-relaxed">Keeps only the N most recent unique-content versions (default 7). Deduplicates by SHA — if the file hasn't changed since the last backup, no new archive is created. Oldest versions are automatically pruned.</p>
            </div>
          </div>
        </div>

        <div class="feature-card rounded-xl p-6">
          <div class="flex items-start gap-4">
            <div class="w-12 h-12 rounded-lg bg-amber-500/10 flex items-center justify-center flex-shrink-0">
              <span class="text-2xl">⚙️</span>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-white mb-2">Daemon + Config</h3>
              <p class="text-slate-400 leading-relaxed">Runs as a background daemon with PID file management. JSON configuration at <code>~/.config/gob-cli/config.json</code> supports multiple backup targets with hot-reload — edit the config without restarting.</p>
            </div>
          </div>
        </div>
