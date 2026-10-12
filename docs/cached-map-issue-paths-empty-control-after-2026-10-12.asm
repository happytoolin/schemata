TEXT github.com/happytoolin/velo/benchmarks/validator/mapvalue.(*LargeMap).Validate(SB) /Users/pacific/Developer/velo/benchmarks/validator/mapvalue/velo.gen.go
  velo.gen.go:368	0x10046bf10		f9400b90		MOVD 16(R28), R16									
  velo.gen.go:368	0x10046bf14		d10483f1		SUB $288, RSP, R17									
  velo.gen.go:368	0x10046bf18		eb10023f		CMP R16, R17										
  velo.gen.go:368	0x10046bf1c		54001989		BLS 204(PC)										
  velo.gen.go:368	0x10046bf20		d10683f4		SUB $416, RSP, R20									
  velo.gen.go:368	0x10046bf24		a93ffa9d		STP (R29, R30), -8(R20)									
  velo.gen.go:368	0x10046bf28		9100029f		MOVD R20, RSP										
  velo.gen.go:368	0x10046bf2c		d10023fd		SUB $8, RSP, R29									
  velo.gen.go:369	0x10046bf30		b40006a0		CBZ R0, 53(PC)										
  velo.gen.go:372	0x10046bf34		f9400004		MOVD (R0), R4										
  velo.gen.go:372	0x10046bf38		b4000064		CBZ R4, 3(PC)										
  velo.gen.go:372	0x10046bf3c		f9400082		MOVD (R4), R2										
  velo.gen.go:372	0x10046bf40		14000002		JMP 2(PC)										
  velo.gen.go:373	0x10046bf44		aa1f03e2		MOVD ZR, R2										
  velo.gen.go:369	0x10046bf48		f900d7e0		MOVD R0, 424(RSP)									
  velo.gen.go:374	0x10046bf4c		f100005f		CMP $0, R2										
  velo.gen.go:374	0x10046bf50		5400054d		BLE 42(PC)										
  velo.gen.go:373	0x10046bf54		f9002fe2		MOVD R2, 88(RSP)									
  velo.gen.go:375	0x10046bf58		9101e3e3		ADD $120, RSP, R3									
  velo.gen.go:375	0x10046bf5c		a9007c7f		STP (ZR, ZR), (R3)									
  velo.gen.go:375	0x10046bf60		a9017c7f		STP (ZR, ZR), 16(R3)									
  velo.gen.go:375	0x10046bf64		a9027c7f		STP (ZR, ZR), 32(R3)									
  velo.gen.go:375	0x10046bf68		a9037c7f		STP (ZR, ZR), 48(R3)									
  velo.gen.go:375	0x10046bf6c		a9047c7f		STP (ZR, ZR), 64(R3)									
  velo.gen.go:375	0x10046bf70		a9057c7f		STP (ZR, ZR), 80(R3)									
  velo.gen.go:375	0x10046bf74		a9067c7f		STP (ZR, ZR), 96(R3)									
  velo.gen.go:375	0x10046bf78		a9077c7f		STP (ZR, ZR), 112(R3)									
  velo.gen.go:376	0x10046bf7c		f100205f		CMP $8, R2										
  velo.gen.go:376	0x10046bf80		b27d03e4		ORR $8, ZR, R4										
  velo.gen.go:376	0x10046bf84		9a82c084		CSEL GT, R4, R2, R4									
  velo.gen.go:377	0x10046bf88		5400006c		BGT 3(PC)										
  velo.gen.go:377	0x10046bf8c		b27d03e1		ORR $8, ZR, R1										
  velo.gen.go:377	0x10046bf90		14000009		JMP 9(PC)										
  velo.gen.go:378	0x10046bf94		90002860		ADRP 5292032(PC), R0									
  velo.gen.go:378	0x10046bf98		91214000		ADD $2128, R0, R0									
  velo.gen.go:378	0x10046bf9c		aa0203e1		MOVD R2, R1										
  velo.gen.go:378	0x10046bfa0		97f07044		CALL runtime.makeslice(SB)								
  velo.gen.go:380	0x10046bfa4		aa0003e3		MOVD R0, R3										
  velo.gen.go:380	0x10046bfa8		f9402fe4		MOVD 88(RSP), R4									
  velo.gen.go:380	0x10046bfac		aa0403e1		MOVD R4, R1										
  velo.gen.go:381	0x10046bfb0		f940d7e0		MOVD 424(RSP), R0									
  velo.gen.go:380	0x10046bfb4		f90027e1		MOVD R1, 72(RSP)									
  velo.gen.go:380	0x10046bfb8		f90023e4		MOVD R4, 64(RSP)									
  velo.gen.go:380	0x10046bfbc		f9003be3		MOVD R3, 112(RSP)									
  velo.gen.go:381	0x10046bfc0		f9400001		MOVD (R0), R1										
  iter.go:27		0x10046bfc4		9104e3e2		ADD $312, RSP, R2									
  iter.go:27		0x10046bfc8		a9007c5f		STP (ZR, ZR), (R2)									
  iter.go:27		0x10046bfcc		a9017c5f		STP (ZR, ZR), 16(R2)									
  iter.go:27		0x10046bfd0		a9027c5f		STP (ZR, ZR), 32(R2)									
  iter.go:27		0x10046bfd4		a9037c5f		STP (ZR, ZR), 48(R2)									
  iter.go:27		0x10046bfd8		a9047c5f		STP (ZR, ZR), 64(R2)									
  iter.go:27		0x10046bfdc		a9057c5f		STP (ZR, ZR), 80(R2)									
  iter.go:27		0x10046bfe0		f0002720		ADRP 5140480(PC), R0									
  iter.go:27		0x10046bfe4		91118000		ADD $1120, R0, R0									
  iter.go:27		0x10046bfe8		97eed8a6		CALL runtime.mapIterStart(SB)								
  iter.go:27		0x10046bfec		aa1f03e0		MOVD ZR, R0										
  iter.go:27		0x10046bff0		b24003e1		ORR $1, ZR, R1										
  iter.go:27		0x10046bff4		14000050		JMP 80(PC)										
  velo.gen.go:396	0x10046bff8		aa1f03e1		MOVD ZR, R1										
  velo.gen.go:396	0x10046bffc		aa1f03e2		MOVD ZR, R2										
  velo.gen.go:374	0x10046c000		14000008		JMP 8(PC)										
  velo.gen.go:370	0x10046c004		f0002b40		ADRP 5681152(PC), R0									
  velo.gen.go:370	0x10046c008		91116000		ADD $1112, R0, R0									
  velo.gen.go:370	0x10046c00c		d0002381		ADRP 4661248(PC), R1									
  velo.gen.go:370	0x10046c010		91388021		ADD $3616, R1, R1									
  velo.gen.go:370	0x10046c014		a97ffbfd		LDP -8(RSP), (R29, R30)									
  velo.gen.go:370	0x10046c018		910683ff		ADD $416, RSP, RSP									
  velo.gen.go:370	0x10046c01c		d65f03c0		RET											
  velo.gen.go:396	0x10046c020		14000006		JMP 6(PC)										
  velo.gen.go:396	0x10046c024		f94083e4		MOVD 256(RSP), R4									
  velo.gen.go:396	0x10046c028		91004081		ADD $16, R4, R1										
  velo.gen.go:396	0x10046c02c		f94037e4		MOVD 104(RSP), R4									
  velo.gen.go:396	0x10046c030		d1000482		SUB $1, R4, R2										
  velo.gen.go:398	0x10046c034		f940d7e0		MOVD 424(RSP), R0									
  velo.gen.go:396	0x10046c038		f100005f		CMP $0, R2										
  velo.gen.go:396	0x10046c03c		5400062d		BLE 49(PC)										
  velo.gen.go:396	0x10046c040		f90037e2		MOVD R2, 104(RSP)									
  velo.gen.go:396	0x10046c044		f90083e1		MOVD R1, 256(RSP)									
  velo.gen.go:396	0x10046c048		a9401424		LDP (R1), (R4, R5)									
  velo.gen.go:396	0x10046c04c		f90033e5		MOVD R5, 96(RSP)									
  velo.gen.go:396	0x10046c050		f9007fe4		MOVD R4, 248(RSP)									
  velo.gen.go:398	0x10046c054		a91297e4		STP (R4, R5), 296(RSP)									
  velo.gen.go:398	0x10046c058		f9400001		MOVD (R0), R1										
  velo.gen.go:398	0x10046c05c		d0002720		ADRP 5136384(PC), R0									
  velo.gen.go:398	0x10046c060		91118000		ADD $1120, R0, R0									
  velo.gen.go:398	0x10046c064		9104a3e2		ADD $296, RSP, R2									
  velo.gen.go:398	0x10046c068		90000323		ADRP 409600(PC), R3									
  velo.gen.go:398	0x10046c06c		91180063		ADD $1536, R3, R3									
  velo.gen.go:398	0x10046c070		97eed86c		CALL runtime.mapaccess1_fat(SB)								
  velo.gen.go:400	0x10046c074		a9400400		LDP (R0), (R0, R1)									
  velo.gen.go:400	0x10046c078		97f74492		CALL github.com/happytoolin/velo.RuneLength(SB)						
  velo.gen.go:401	0x10046c07c		b7f80060		TBNZ $63, R0, 3(PC)									
  velo.gen.go:401	0x10046c080		f1000c1f		CMP $3, R0										
  velo.gen.go:401	0x10046c084		54fffd00		BEQ -24(PC)										
  velo.gen.go:402	0x10046c088		f9407fe0		MOVD 248(RSP), R0									
  velo.gen.go:402	0x10046c08c		f94033e1		MOVD 96(RSP), R1									
  velo.gen.go:402	0x10046c090		97f747f8		CALL github.com/happytoolin/velo.EscapePointerToken(SB)					
  velo.gen.go:402	0x10046c094		a91287e0		STP (R0, R1), 296(RSP)									
  velo.gen.go:402	0x10046c098		a910ffff		STP (ZR, ZR), 264(RSP)									
  velo.gen.go:402	0x10046c09c		a911ffff		STP (ZR, ZR), 280(RSP)									
  velo.gen.go:402	0x10046c0a0		a95293e3		LDP 296(RSP), (R3, R4)									
  velo.gen.go:402	0x10046c0a4		aa1f03e0		MOVD ZR, R0										
  velo.gen.go:402	0x10046c0a8		d0000181		ADRP 204800(PC), R1									
  velo.gen.go:402	0x10046c0ac		91273421		ADD $2509, R1, R1									
  velo.gen.go:402	0x10046c0b0		b27d03e2		ORR $8, ZR, R2										
  velo.gen.go:402	0x10046c0b4		d0000145		ADRP 172032(PC), R5									
  velo.gen.go:402	0x10046c0b8		9134b4a5		ADD $3373, R5, R5									
  velo.gen.go:402	0x10046c0bc		d28000a6		MOVD $5, R6										
  velo.gen.go:402	0x10046c0c0		97eff2e4		CALL runtime.concatstring3(SB)								
  velo.gen.go:402	0x10046c0c4		a91087e0		STP (R0, R1), 264(RSP)									
  velo.gen.go:402	0x10046c0c8		b0000142		ADRP 167936(PC), R2									
  velo.gen.go:402	0x10046c0cc		9116fc42		ADD $1471, R2, R2									
  velo.gen.go:402	0x10046c0d0		b24007e3		ORR $3, ZR, R3										
  velo.gen.go:402	0x10046c0d4		a9118fe2		STP (R2, R3), 280(RSP)									
  velo.gen.go:402	0x10046c0d8		90002a20		ADRP 5521408(PC), R0									
  velo.gen.go:402	0x10046c0dc		9131a000		ADD $3176, R0, R0									
  velo.gen.go:402	0x10046c0e0		910423e1		ADD $264, RSP, R1									
  velo.gen.go:402	0x10046c0e4		97eeba3b		CALL runtime.convT(SB)									
  velo.gen.go:402	0x10046c0e8		aa0003e1		MOVD R0, R1										
  velo.gen.go:402	0x10046c0ec		f0002b40		ADRP 5681152(PC), R0									
  velo.gen.go:402	0x10046c0f0		91116000		ADD $1112, R0, R0									
  velo.gen.go:402	0x10046c0f4		a97ffbfd		LDP -8(RSP), (R29, R30)									
  velo.gen.go:402	0x10046c0f8		910683ff		ADD $416, RSP, RSP									
  velo.gen.go:402	0x10046c0fc		d65f03c0		RET											
  velo.gen.go:405	0x10046c100		aa1f03e0		MOVD ZR, R0										
  velo.gen.go:405	0x10046c104		aa1f03e1		MOVD ZR, R1										
  velo.gen.go:405	0x10046c108		a97ffbfd		LDP -8(RSP), (R29, R30)									
  velo.gen.go:405	0x10046c10c		910683ff		ADD $416, RSP, RSP									
  velo.gen.go:405	0x10046c110		d65f03c0		RET											
  velo.gen.go:383	0x10046c114		f9002be7		MOVD R7, 80(RSP)									
  iter.go:27		0x10046c118		9104e3e0		ADD $312, RSP, R0									
  iter.go:27		0x10046c11c		97eed875		CALL runtime.mapIterNext(SB)								
  iter.go:28		0x10046c120		f9402fe1		MOVD 88(RSP), R1									
  iter.go:28		0x10046c124		f9402be0		MOVD 80(RSP), R0									
  iter.go:28		0x10046c128		eb00003f		CMP R0, R1										
  iter.go:28		0x10046c12c		9a9f07e2		CSET NE, R2										
  iter.go:27		0x10046c130		aa0203e1		MOVD R2, R1										
  iter.go:27		0x10046c134		f9409fe7		MOVD 312(RSP), R7									
  iter.go:27		0x10046c138		b40002c7		CBZ R7, 22(PC)										
  iter.go:27		0x10046c13c		a94020e7		LDP (R7), (R7, R8)									
  velo.gen.go:381	0x10046c140		f100043f		CMP $1, R1										
  velo.gen.go:381	0x10046c144		540007e1		BNE 63(PC)										
  velo.gen.go:382	0x10046c148		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:382	0x10046c14c		eb05001f		CMP R5, R0										
  velo.gen.go:382	0x10046c150		54000762		BCS 59(PC)										
  velo.gen.go:382	0x10046c154		f9403be1		MOVD 112(RSP), R1									
  velo.gen.go:382	0x10046c158		8b001029		ADD R0<<4, R1, R9									
  velo.gen.go:382	0x10046c15c		f9000528		MOVD R8, 8(R9)										
  velo.gen.go:382	0x10046c160		900031fb		ADRP 6537216(PC), R27									
  velo.gen.go:382	0x10046c164		b94ea368		MOVWU 3744(R27), R8									
  velo.gen.go:382	0x10046c168		34000088		CBZW R8, 4(PC)										
  velo.gen.go:382	0x10046c16c		f9400128		MOVD (R9), R8										
  velo.gen.go:382	0x10046c170		97f08394		CALL runtime.gcWriteBarrier2(SB)							
  velo.gen.go:382	0x10046c174		a9002327		STP (R7, R8), (R25)									
  velo.gen.go:382	0x10046c178		f9000127		MOVD R7, (R9)										
  velo.gen.go:383	0x10046c17c		91000407		ADD $1, R0, R7										
  iter.go:28		0x10046c180		f9402fe8		MOVD 88(RSP), R8									
  iter.go:28		0x10046c184		eb07011f		CMP R7, R8										
  iter.go:28		0x10046c188		54fffc61		BNE -29(PC)										
  iter.go:28		0x10046c18c		14000003		JMP 3(PC)										
  velo.gen.go:396	0x10046c190		f9403be1		MOVD 112(RSP), R1									
  velo.gen.go:388	0x10046c194		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:388	0x10046c198		f10008bf		CMP $2, R5										
  velo.gen.go:388	0x10046c19c		540001c0		BEQ 14(PC)										
  velo.gen.go:392	0x10046c1a0		5400048d		BLE 36(PC)										
  sort.go:18		0x10046c1a4		900023c0		ADRP 4685824(PC), R0									
  sort.go:18		0x10046c1a8		91088000		ADD $544, R0, R0									
  sort.go:18		0x10046c1ac		dac010a7		CLZ R5, R7										
  sort.go:18		0x10046c1b0		b27a03e8		ORR $64, ZR, R8										
  sort.go:18		0x10046c1b4		cb070106		SUB R7, R8, R6										
  sort.go:18		0x10046c1b8		aa0503e2		MOVD R5, R2										
  sort.go:18		0x10046c1bc		f94027e3		MOVD 72(RSP), R3									
  sort.go:18		0x10046c1c0		aa1f03e4		MOVD ZR, R4										
  sort.go:18		0x10046c1c4		97f28dbb		CALL slices.pdqsortOrdered[go.shape.string](SB)						
  velo.gen.go:396	0x10046c1c8		f9403be1		MOVD 112(RSP), R1									
  velo.gen.go:396	0x10046c1cc		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:393	0x10046c1d0		14000018		JMP 24(PC)										
  velo.gen.go:389	0x10046c1d4		a9411020		LDP 16(R1), (R0, R4)									
  velo.gen.go:389	0x10046c1d8		a9400c22		LDP (R1), (R2, R3)									
  velo.gen.go:389	0x10046c1dc		aa0403e1		MOVD R4, R1										
  velo.gen.go:389	0x10046c1e0		97ee5658		CALL runtime.cmpstring(SB)								
  velo.gen.go:389	0x10046c1e4		b6f80200		TBZ $63, R0, 16(PC)									
  velo.gen.go:390	0x10046c1e8		f9403be4		MOVD 112(RSP), R4									
  velo.gen.go:390	0x10046c1ec		a9411885		LDP 16(R4), (R5, R6)									
  velo.gen.go:390	0x10046c1f0		a9402087		LDP (R4), (R7, R8)									
  velo.gen.go:390	0x10046c1f4		f9000486		MOVD R6, 8(R4)										
  velo.gen.go:390	0x10046c1f8		900031fb		ADRP 6537216(PC), R27									
  velo.gen.go:390	0x10046c1fc		b94ea366		MOVWU 3744(R27), R6									
  velo.gen.go:390	0x10046c200		340000c6		CBZW R6, 6(PC)										
  velo.gen.go:390	0x10046c204		f9400086		MOVD (R4), R6										
  velo.gen.go:390	0x10046c208		f9400889		MOVD 16(R4), R9										
  velo.gen.go:390	0x10046c20c		97f08375		CALL runtime.gcWriteBarrier4(SB)							
  velo.gen.go:390	0x10046c210		a9001b25		STP (R5, R6), (R25)									
  velo.gen.go:390	0x10046c214		a9012727		STP (R7, R9), 16(R25)									
  velo.gen.go:390	0x10046c218		f9000085		MOVD R5, (R4)										
  velo.gen.go:390	0x10046c21c		a9012087		STP (R7, R8), 16(R4)									
  velo.gen.go:390	0x10046c220		14000002		JMP 2(PC)										
  velo.gen.go:396	0x10046c224		f9403be4		MOVD 112(RSP), R4									
  velo.gen.go:396	0x10046c228		aa0403e1		MOVD R4, R1										
  velo.gen.go:396	0x10046c22c		f94023e5		MOVD 64(RSP), R5									
  velo.gen.go:398	0x10046c230		f940d7e0		MOVD 424(RSP), R0									
  velo.gen.go:396	0x10046c234		aa0503e2		MOVD R5, R2										
  velo.gen.go:396	0x10046c238		17ffff7a		JMP -134(PC)										
  velo.gen.go:382	0x10046c23c		97f08415		CALL runtime.panicBounds(SB)								
  velo.gen.go:381	0x10046c240		aa0103e0		MOVD R1, R0										
  velo.gen.go:381	0x10046c244		97ef7547		CALL runtime.panicrangestate(SB)							
  velo.gen.go:381	0x10046c248		d503201f		NOOP											
  velo.gen.go:368	0x10046c24c		f90007e0		MOVD R0, 8(RSP)										
  velo.gen.go:368	0x10046c250		aa1e03e3		MOVD R30, R3										
  velo.gen.go:368	0x10046c254		97f07bcb		CALL runtime.morestack_noctxt.abi0(SB)							
  velo.gen.go:368	0x10046c258		f94007e0		MOVD 8(RSP), R0										
  velo.gen.go:368	0x10046c25c		17ffff2d		JMP github.com/happytoolin/velo/benchmarks/validator/mapvalue.(*LargeMap).Validate(SB)	
