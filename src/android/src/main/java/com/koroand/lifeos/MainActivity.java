package com.koroand.lifeos;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.Bundle;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.app.AlarmManager;
import android.app.PendingIntent;
import android.content.Context;
import android.webkit.PermissionRequest;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.Inet4Address;
import java.net.InetAddress;
import java.net.NetworkInterface;
import java.net.URL;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

/**
 * LIFEOS for Android, by Koroand.
 *
 * The phone app runs the exact same LIFEOS codebase as the laptop
 * (embedded as a fallback), and when the laptop is reachable on
 * Wi-Fi, the laptop hotspot, or a USB-C tether it loads the live
 * app from the laptop hub so both devices sync in real time with
 * no internet and no cloud.
 */
public class MainActivity extends Activity {
    private static final int REQ_PERMISSIONS = 41;
    private static final int REQ_FILE = 42;
    private WebView web;
    private ProgressBar progress;
    private SharedPreferences prefs;
    private ValueCallback<Uri[]> fileCallback;
    private boolean pageFailed;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        prefs = getSharedPreferences("lifeos", MODE_PRIVATE);

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(Color.parseColor("#0b132b"));
        web = new WebView(this);
        web.setLayoutParams(new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        root.addView(web);
        progress = new ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal);
        progress.setLayoutParams(new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, 6, Gravity.TOP));
        progress.setMax(100);
        root.addView(progress);
        setContentView(root);
        // Keep the app above the phone's system navigation bar / gesture area.
        root.setOnApplyWindowInsetsListener((v, insets) -> {
            int top = insets.getSystemWindowInsetTop();
            int bottom = insets.getSystemWindowInsetBottom();
            v.setPadding(0, top, 0, bottom);
            return insets;
        });

        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        s.setLoadWithOverviewMode(true);
        s.setUseWideViewPort(true);
        s.setSupportZoom(false);
        s.setBuiltInZoomControls(false);
        s.setCacheMode(WebSettings.LOAD_DEFAULT);
        s.setMixedContentMode(WebSettings.MIXED_CONTENT_ALWAYS_ALLOW);
        CookieManager.getInstance().setAcceptCookie(true);

        web.addJavascriptInterface(new LifeosBridge(), "LifeosBridge");
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public void onProgressChanged(WebView view, int newProgress) {
                progress.setProgress(newProgress);
                progress.setVisibility(newProgress >= 100 ? View.GONE : View.VISIBLE);
            }

            @Override
            public void onPermissionRequest(final PermissionRequest request) {
                // Camera / microphone for snapshots and voice brain dump.
                runOnUiThread(() -> request.grant(request.getResources()));
            }

            @Override
            public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback,
                                             FileChooserParams params) {
                fileCallback = callback;
                Intent intent = new Intent(Intent.ACTION_GET_CONTENT);
                intent.setType("*/*");
                intent.addCategory(Intent.CATEGORY_OPENABLE);
                try {
                    startActivityForResult(Intent.createChooser(intent, "Choose backup file"), REQ_FILE);
                } catch (Exception e) {
                    fileCallback = null;
                    return false;
                }
                return true;
            }
        });
        web.setWebViewClient(new WebViewClient() {
            @Override
            public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
                if (request.isForMainFrame()) {
                    pageFailed = true;
                    showConnectionDialog();
                }
            }
        });

        requestRuntimePermissions();
        String saved = prefs.getString("server", "");
        if (saved.isEmpty()) {
            showSetup();
        } else {
            loadServer(saved);
        }
    }

    public class LifeosBridge {
        @JavascriptInterface
        public void updateWidget(String top3Text) {
            prefs.edit().putString("widget_top3", top3Text).apply();
            Top3Widget.refresh(MainActivity.this);
        }

        @JavascriptInterface
        public void syncReminders(String json) {
            prefs.edit().putString("reminders", json).apply();
            try {
                org.json.JSONArray arr = new org.json.JSONArray(json);
                for (int i = 0; i < arr.length(); i++) {
                    org.json.JSONObject o = arr.getJSONObject(i);
                    scheduleReminder(MainActivity.this, o.getString("id"),
                            o.getString("title"), o.getLong("at"));
                }
            } catch (Exception ignored) {}
        }
    }

    public static void scheduleReminder(Context context, String id, String title, long atMillis) {
        if (atMillis <= System.currentTimeMillis()) return;
        AlarmManager am = (AlarmManager) context.getSystemService(Context.ALARM_SERVICE);
        Intent intent = new Intent(context, ReminderReceiver.class);
        intent.putExtra("title", title);
        PendingIntent pi = PendingIntent.getBroadcast(context, id.hashCode(), intent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        try {
            if (android.os.Build.VERSION.SDK_INT >= 23) {
                am.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, atMillis, pi);
            } else {
                am.set(AlarmManager.RTC_WAKEUP, atMillis, pi);
            }
        } catch (SecurityException e) {
            am.set(AlarmManager.RTC_WAKEUP, atMillis, pi);
        }
    }

    private void requestRuntimePermissions() {
        List<String> need = new ArrayList<>();
        String[] wanted = {Manifest.permission.CAMERA, Manifest.permission.RECORD_AUDIO};
        for (String p : wanted) {
            if (checkSelfPermission(p) != PackageManager.PERMISSION_GRANTED) need.add(p);
        }
        if (android.os.Build.VERSION.SDK_INT >= 33 &&
                checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            need.add(Manifest.permission.POST_NOTIFICATIONS);
        }
        if (!need.isEmpty()) requestPermissions(need.toArray(new String[0]), REQ_PERMISSIONS);
    }

    private void loadServer(String base) {
        pageFailed = false;
        web.loadUrl(base.endsWith("/") ? base : base + "/");
    }

    private void loadOffline() {
        pageFailed = false;
        web.loadUrl("file:///android_asset/index.html");
        Toast.makeText(this, "Offline mode — changes sync when the laptop is reachable",
                Toast.LENGTH_LONG).show();
    }

    private void showSetup() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        int pad = (int) (24 * getResources().getDisplayMetrics().density);
        box.setPadding(pad, pad, pad, pad);
        TextView info = new TextView(this);
        info.setText("Connect to your laptop.\n\n" +
                "1. Open LIFEOS on the laptop → Device Centre → Phone sync.\n" +
                "2. Keep both on the same Wi-Fi, the laptop hotspot, or a USB-C cable with USB tethering on.\n" +
                "3. Tap Find my laptop, or type the address shown there.\n\n" +
                "No internet needed. LIFEOS by Koroand.");
        box.addView(info);
        final EditText input = new EditText(this);
        input.setHint("http://192.168.1.20:8765/");
        input.setSingleLine(true);
        box.addView(input);
        Button find = new Button(this);
        find.setText("Find my laptop automatically");
        box.addView(find);
        final AlertDialog dialog = new AlertDialog.Builder(this)
                .setTitle("LIFEOS — Phone sync")
                .setView(box)
                .setPositiveButton("Connect", (d, w) -> {
                    String url = input.getText().toString().trim();
                    if (!url.startsWith("http")) url = "http://" + url;
                    prefs.edit().putString("server", url).apply();
                    loadServer(url);
                })
                .setNeutralButton("Use offline", (d, w) -> loadOffline())
                .setCancelable(false)
                .create();
        find.setOnClickListener(v -> {
            find.setText("Searching…");
            find.setEnabled(false);
            discover(found -> runOnUiThread(() -> {
                find.setEnabled(true);
                find.setText("Find my laptop automatically");
                if (found != null) {
                    input.setText(found);
                    Toast.makeText(this, "Found your laptop: " + found, Toast.LENGTH_LONG).show();
                } else {
                    Toast.makeText(this, "Not found. Check Wi-Fi / hotspot / USB tethering, " +
                            "and that LIFEOS is open on the laptop.", Toast.LENGTH_LONG).show();
                }
            }));
        });
        dialog.show();
    }

    private void showConnectionDialog() {
        if (isFinishing()) return;
        new AlertDialog.Builder(this)
                .setTitle("Can't reach your laptop")
                .setMessage("Check the laptop is on, LIFEOS is open there, and both devices " +
                        "share Wi-Fi, the laptop hotspot, or a USB-C tether.")
                .setPositiveButton("Retry", (d, w) -> {
                    String saved = prefs.getString("server", "");
                    if (saved.isEmpty()) showSetup(); else loadServer(saved);
                })
                .setNeutralButton("Change address", (d, w) -> showSetup())
                .setNegativeButton("Use offline", (d, w) -> loadOffline())
                .show();
    }

    interface FoundCallback { void onFound(String url); }

    /** Scans local subnets (Wi-Fi, hotspot, USB tether) for the LIFEOS hub. */
    private void discover(FoundCallback callback) {
        new Thread(() -> {
            List<String> bases = new ArrayList<>();
            try {
                for (NetworkInterface iface : Collections.list(NetworkInterface.getNetworkInterfaces())) {
                    if (!iface.isUp() || iface.isLoopback()) continue;
                    for (InetAddress addr : Collections.list(iface.getInetAddresses())) {
                        if (addr instanceof Inet4Address && addr.isSiteLocalAddress()) {
                            String ip = addr.getHostAddress();
                            bases.add(ip.substring(0, ip.lastIndexOf('.') + 1));
                        }
                    }
                }
            } catch (Exception ignored) {}
            // Common hotspot / tether gateways first.
            bases.add(0, "192.168.137.");
            AtomicReference<String> found = new AtomicReference<>();
            ExecutorService pool = Executors.newFixedThreadPool(48);
            for (String base : bases) {
                for (int i = 1; i < 255 && found.get() == null; i++) {
                    final String host = base + i;
                    pool.submit(() -> {
                        if (found.get() != null) return;
                        try {
                            HttpURLConnection c = (HttpURLConnection)
                                    new URL("http://" + host + ":8765/api/health").openConnection();
                            c.setConnectTimeout(350);
                            c.setReadTimeout(350);
                            if (c.getResponseCode() == 200) {
                                BufferedReader r = new BufferedReader(
                                        new InputStreamReader(c.getInputStream()));
                                String body = r.readLine();
                                if (body != null && body.contains("LIFEOS")) {
                                    found.compareAndSet(null, "http://" + host + ":8765/");
                                }
                            }
                            c.disconnect();
                        } catch (Exception ignored) {}
                    });
                }
            }
            pool.shutdown();
            try { pool.awaitTermination(20, TimeUnit.SECONDS); } catch (InterruptedException ignored) {}
            callback.onFound(found.get());
        }).start();
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == REQ_FILE && fileCallback != null) {
            Uri[] result = null;
            if (resultCode == RESULT_OK && data != null && data.getData() != null) {
                result = new Uri[]{data.getData()};
            }
            fileCallback.onReceiveValue(result);
            fileCallback = null;
        }
    }

    @Override
    public void onBackPressed() {
        if (web.canGoBack()) web.goBack();
        else super.onBackPressed();
    }

    @Override
    protected void onPause() {
        super.onPause();
        web.onPause();
    }

    @Override
    protected void onResume() {
        super.onResume();
        web.onResume();
    }

    @Override
    protected void onDestroy() {
        if (web != null) {
            web.stopLoading();
            web.destroy();
        }
        super.onDestroy();
    }
}
