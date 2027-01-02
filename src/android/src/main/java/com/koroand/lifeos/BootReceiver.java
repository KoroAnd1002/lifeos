package com.koroand.lifeos;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;

import org.json.JSONArray;
import org.json.JSONObject;

public class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context context, Intent intent) {
        SharedPreferences prefs = context.getSharedPreferences("lifeos", Context.MODE_PRIVATE);
        String json = prefs.getString("reminders", "[]");
        try {
            JSONArray arr = new JSONArray(json);
            for (int i = 0; i < arr.length(); i++) {
                JSONObject o = arr.getJSONObject(i);
                MainActivity.scheduleReminder(context, o.getString("id"),
                        o.getString("title"), o.getLong("at"));
            }
        } catch (Exception ignored) {}
        Top3Widget.refresh(context);
    }
}
