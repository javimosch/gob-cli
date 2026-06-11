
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
              <h3 class="text-xl font-semibold text-white mb-2">Encrypted Archives + Auth + Rate Limiting</h3>
              <p class="text-slate-400 leading-relaxed">Each backup is stored as a password-protected zip. The web UI and API are protected with HTTP Basic Auth and a per-IP sliding window rate limiter (30 req/min default) to prevent brute force attacks.</p>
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
              <p class="text-slate-400 leading-relaxed">Keeps only the N most recent unique-content versions (default 7). Deduplicates by SHA — no new archive if content hasn't changed. Oldest versions are automatically pruned.</p>
            </div>
          </div>
        </div>

        <div class="feature-card rounded-xl p-6">
          <div class="flex items-start gap-4">
            <div class="w-12 h-12 rounded-lg bg-cyan-500/10 flex items-center justify-center flex-shrink-0">
              <span class="text-2xl">🌐</span>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-white mb-2">Web UI + Archive Browser</h3>
              <p class="text-slate-400 leading-relaxed">Optional authenticated web UI to browse backup targets, expand archive lists with timestamps and SHAs, and download zip archives with one click. Configurable bind address to expose behind a reverse proxy.</p>
            </div>
          </div>
        </div>

        <div class="feature-card rounded-xl p-6">
          <div class="flex items-start gap-4">
            <div class="w-12 h-12 rounded-lg bg-amber-500/10 flex items-center justify-center flex-shrink-0">
              <span class="text-2xl">⚙️</span>
            </div>
            <div>
              <h3 class="text-xl font-semibold text-white mb-2">Daemon + Config Hot-Reload</h3>
              <p class="text-slate-400 leading-relaxed">Runs as a background daemon with PID file management. JSON configuration supports multiple backup targets with hot-reload — edit the config without restarting.</p>
            </div>
          </div>
        </div>
