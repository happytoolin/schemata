# Direct index byte stores assembly evidence

The two sealed native binaries use the same benchmark models. The earlier formatter calls runtime.memmove for the three-byte index copy. The candidate writes three bytes into the final buffer. Prefix and suffix copying remain. This explains a concrete instruction change. Paired measurements establish the timing result.

## Before

```text
  path.go:32		0x10023e204		97f93ca7		CALL runtime.memmove(SB)				
  path.go:33		0x10023e250		97f93c94		CALL runtime.memmove(SB)				
  path.go:34		0x10023e2a8		97f93c7e		CALL runtime.memmove(SB)				
```

## After

```text
  path.go:31		0x10023e1f0		97f93cac		CALL runtime.memmove(SB)				
  path.go:32		0x10023e220		382168e4		MOVB R4, (R7)(R1)					
  path.go:32		0x10023e230		382868e4		MOVB R4, (R7)(R8)					
  path.go:32		0x10023e244		382468e5		MOVB R5, (R7)(R4)					
  path.go:34		0x10023e280		97f93c88		CALL runtime.memmove(SB)				
```
