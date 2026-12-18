package org.giode.widgets;

import android.app.DatePickerDialog;
import android.app.Dialog;
import android.app.TimePickerDialog;
import android.content.Context;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.graphics.SurfaceTexture;
import android.graphics.drawable.GradientDrawable;
import android.hardware.Camera;
import android.net.Uri;
import android.text.Editable;
import android.text.InputType;
import android.text.TextWatcher;
import android.view.Gravity;
import android.view.TextureView;
import android.view.View;
import android.view.ViewGroup;
import android.widget.*;
import java.io.IOException;
import java.util.Calendar;
import java.util.Locale;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

// Packaged by gogio only for programs importing the native package.
public final class GiodeControl {
    private static native void event(long token, String text);
    private final long token;
    private final FrameLayout clip;
    private final String kind;
    private final View control;
    private boolean updating, closed;
    private int selected = -1;
    private Dialog dialog;
    private final Calendar date = Calendar.getInstance();

    public GiodeControl(View host, long id, String type) {
        token = id;
        kind = type;
        Context ctx = host.getContext();
        clip = new FrameLayout(ctx);
        clip.setVisibility(View.GONE);
        control = create(ctx);
        clip.addView(control, params(0, 0, 1, 1));
        ((FrameLayout)host.getParent()).addView(clip, params(0, 0, 1, 1));
    }

    private void send(String value) {
        if (!updating && !closed) event(token, value);
    }

    private View create(Context ctx) {
        switch (kind) {
        case "button": case "floating":
            Button b = new Button(ctx);
            if (kind.equals("floating")) {
                GradientDrawable bg = new GradientDrawable();
                bg.setShape(GradientDrawable.OVAL);
                bg.setColor(0xff3867d6);
                b.setBackground(bg);
                b.setElevation(8);
            }
            b.setOnClickListener(v -> send(""));
            return b;
        case "checkbox": case "switch":
            CompoundButton toggle = kind.equals("switch") ? new Switch(ctx) : new CheckBox(ctx);
            toggle.setOnCheckedChangeListener((v,on) -> send(Boolean.toString(on)));
            return toggle;
        case "text": case "password": case "search": case "textarea":
            EditText edit = new EditText(ctx);
            edit.setSingleLine(!kind.equals("textarea"));
            if (kind.equals("password"))
                edit.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
            if (kind.equals("search"))
                edit.setImeOptions(android.view.inputmethod.EditorInfo.IME_ACTION_SEARCH);
            edit.addTextChangedListener(new TextWatcher() {
                public void beforeTextChanged(CharSequence s,int a,int b,int c) {}
                public void onTextChanged(CharSequence s,int a,int b,int c) {}
                public void afterTextChanged(Editable s) { send(s.toString()); }
            });
            return edit;
        case "select":
            Spinner spinner = new Spinner(ctx);
            spinner.setOnItemSelectedListener(new AdapterView.OnItemSelectedListener() {
                public void onItemSelected(AdapterView<?> p,View v,int i,long id) {
                    if (i != selected) { selected=i; send(Integer.toString(i)); }
                }
                public void onNothingSelected(AdapterView<?> p) {}
            });
            return spinner;
        case "progress":
            ProgressBar progress = new ProgressBar(ctx,null,android.R.attr.progressBarStyleHorizontal);
            progress.setMax(1000);
            return progress;
        case "slider":
            SeekBar seek = new SeekBar(ctx);
            seek.setMax(1000);
            seek.setOnSeekBarChangeListener(new SeekBar.OnSeekBarChangeListener() {
                public void onStartTrackingTouch(SeekBar s) {}
                public void onStopTrackingTouch(SeekBar s) {}
                public void onProgressChanged(SeekBar s,int p,boolean user) {
                    if (user) send(Float.toString(p/1000f));
                }
            });
            return seek;
        case "calendar":
            CalendarView cal = new CalendarView(ctx);
            cal.setOnDateChangeListener((v,y,m,d) -> send(iso(y,m,d)));
            return cal;
        case "time": case "date":
            Button picker = new Button(ctx);
            picker.setOnClickListener(v -> {
                if (kind.equals("date")) {
                    dialog = new DatePickerDialog(ctx,(p,y,m,d) -> {
                        date.set(y,m,d);
                        picker.setText(iso(y,m,d));
                        send(iso(y,m,d));
                    }, date.get(Calendar.YEAR),date.get(Calendar.MONTH),date.get(Calendar.DAY_OF_MONTH));
                } else {
                    dialog = new TimePickerDialog(ctx,(p,h,m) -> {
                        date.set(Calendar.HOUR_OF_DAY,h);
                        date.set(Calendar.MINUTE,m);
                        String value = String.format(Locale.ROOT,"%02d:%02d",h,m);
                        picker.setText(value);
                        send(value);
                    },date.get(Calendar.HOUR_OF_DAY),date.get(Calendar.MINUTE),true);
                }
                dialog.show();
            });
            return picker;
        case "video":
            VideoView video = new VideoView(ctx);
            video.setMediaController(new MediaController(ctx));
            return video;
        case "camera":
            if (ctx.checkCallingOrSelfPermission("android.permission.CAMERA") != PackageManager.PERMISSION_GRANTED)
                throw new SecurityException("Camera permission required");
            return new Preview(ctx);
        default: throw new IllegalArgumentException(kind);
        }
    }

    private static String iso(int y,int m,int d) {
        return String.format(Locale.ROOT,"%04d-%02d-%02d",y,m+1,d);
    }

    public void apply(String json,boolean write) throws JSONException {
        updating=true;
        try {
            JSONObject p=new JSONObject(json);
            String value=p.getString("Value"), label=p.getString("Label");
            control.setEnabled(!p.getBoolean("Disabled"));
            String name=p.getString("AccessibilityLabel");
            control.setContentDescription(name.isEmpty()?null:name);
            if (control instanceof TextView) {
                TextView text=(TextView)control;
                if (p.getDouble("FontSize")>0) text.setTextSize((float)p.getDouble("FontSize"));
                String accent=p.getString("Accent");
                if (!accent.isEmpty()) text.setTextColor(Color.parseColor(accent.substring(0,7)));
                if (text instanceof EditText) {
                    text.setHint(p.getString("Placeholder"));
                    if (write && !value.contentEquals(text.getText())) text.setText(value);
                } else if (kind.equals("date") || kind.equals("time")) {
                    if (write) text.setText(value.isEmpty()?kind:value);
                } else text.setText(label);
            }
            if (control instanceof Spinner) {
                Spinner spinner=(Spinner)control;
                JSONArray items=p.optJSONArray("Options");
                ArrayAdapter<String> adapter=new ArrayAdapter<>(control.getContext(),android.R.layout.simple_spinner_dropdown_item);
                if (items!=null) for(int i=0;i<items.length();i++) adapter.add(items.getString(i));
                if (write) selected=Integer.parseInt(value);
                spinner.setAdapter(adapter);
                spinner.setSelection(selected);
            }
            if (!write) return;
            if (control instanceof CompoundButton) ((CompoundButton)control).setChecked(Boolean.parseBoolean(value));
            if (control instanceof ProgressBar) ((ProgressBar)control).setProgress(Math.round(Float.parseFloat(value)*1000));
            if ((kind.equals("date") || kind.equals("calendar")) && !value.isEmpty()) {
                String[] parts=value.split("-");
                date.set(Integer.parseInt(parts[0]),Integer.parseInt(parts[1])-1,Integer.parseInt(parts[2]));
                if (control instanceof CalendarView) ((CalendarView)control).setDate(date.getTimeInMillis());
            }
            if (kind.equals("time") && !value.isEmpty()) {
                date.set(Calendar.HOUR_OF_DAY,Integer.parseInt(value.substring(0,2)));
                date.set(Calendar.MINUTE,Integer.parseInt(value.substring(3,5)));
            }
            if (kind.equals("video")) ((VideoView)control).setVideoURI(Uri.parse(value));
        } finally { updating=false; }
    }

    private static FrameLayout.LayoutParams params(int x,int y,int w,int h) {
        FrameLayout.LayoutParams p=new FrameLayout.LayoutParams(w,h,Gravity.LEFT|Gravity.TOP);
        p.leftMargin=x;
        p.topMargin=y;
        return p;
    }
    public void place(int x,int y,int w,int h,int dx,int dy,int width,int height) {
        if (w<=0 || h<=0) {
            clip.setVisibility(View.GONE);
            if (control instanceof Preview) ((Preview)control).stop();
            if (control instanceof VideoView) ((VideoView)control).pause();
            return;
        }
        clip.setLayoutParams(params(x,y,w,h));
        control.setLayoutParams(params(dx,dy,width,height));
        clip.setVisibility(View.VISIBLE);
        if (control instanceof Preview) ((Preview)control).start();
    }
    public void focus() { control.requestFocus(); }
    public View view() { return control; }
    public void close() {
        closed=true;
        if (dialog!=null) dialog.dismiss();
        if (control instanceof VideoView) ((VideoView)control).stopPlayback();
        if (control instanceof Preview) ((Preview)control).stop();
        if (clip.getParent()!=null) ((ViewGroup)clip.getParent()).removeView(clip);
    }

    @SuppressWarnings("deprecation")
    private static final class Preview extends TextureView implements TextureView.SurfaceTextureListener {
        private Camera camera;
        Preview(Context ctx) { super(ctx); setSurfaceTextureListener(this); }
        void start() {
            if (camera!=null || !isAvailable() || !isShown()) return;
            try {
                camera=Camera.open();
                camera.setPreviewTexture(getSurfaceTexture());
                camera.startPreview();
            } catch (IOException | RuntimeException err) {
                stop();
                android.util.Log.e("Giode","Camera preview failed",err);
            }
        }
        void stop() { if (camera!=null) { camera.release(); camera=null; } }
        public void onSurfaceTextureAvailable(SurfaceTexture s,int w,int h) { start(); }
        public boolean onSurfaceTextureDestroyed(SurfaceTexture s) { stop(); return true; }
        public void onSurfaceTextureSizeChanged(SurfaceTexture s,int w,int h) {}
        public void onSurfaceTextureUpdated(SurfaceTexture s) {}
    }
}
